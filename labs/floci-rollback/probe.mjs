import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";

const [mode, marker, expectedRoom, expectedMessage] = process.argv.slice(2);
const api = "http://backend:8080";
const origin = "http://frontend:3000";
const originalText = "Mensaje ficticio antes del rollback";
const resumedText = "Mensaje ficticio después del rollback";
const uuid = /^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i;

async function request(path, status, { method = "GET", body, cookie } = {}) {
  const headers = {};
  if (body) headers["Content-Type"] = "application/json";
  if (cookie) headers.Cookie = cookie;
  const result = await fetch(api + path, {
    method, headers, body: body && JSON.stringify(body),
    redirect: "error", signal: AbortSignal.timeout(5000),
  });
  assert.ok(result.status === status, `${method} ${path}: HTTP ${result.status} (expected ${status})`);
  return result;
}

async function frontendReady() {
  const response = await fetch("http://127.0.0.1:3000/", {
    redirect: "error", signal: AbortSignal.timeout(5000),
  });
  assert.ok(response.ok, `Next.js login page: HTTP ${response.status}`);
  const page = await response.text();
  assert.ok(page.includes("Relay Chat") && page.includes("Entra a tus salas"), "Next.js login page missing");
}

async function ready() {
  await frontendReady();
  const response = await request("/ready", 200);
  assert.equal((await response.json()).status, "ok", "Go API did not return ready");
}

async function unavailable() {
  await frontendReady();
  let response;
  try {
    response = await fetch(api + "/ready", { signal: AbortSignal.timeout(5000), redirect: "error" });
  } catch (error) {
    // A stopped service can be absent from Docker DNS or still point at an
    // unroutable address. The caller independently checked exit and logs.
    if (error?.name === "TimeoutError" || (error instanceof TypeError && error.message === "fetch failed")) return;
    throw error;
  }
  throw new Error(`Candidate unexpectedly answered on /ready: HTTP ${response.status}`);
}

async function authenticate(name, register) {
  const password = process.env.RELAY_LAB_FIXTURE_PASSWORD;
  assert.ok(password, "Synthetic fixture password missing");
  const credentials = { email: `${name.toLowerCase()}-${marker}@example.com`, password };
  if (register) {
    await request("/api/v1/auth/register", 201, {
      method: "POST", body: { ...credentials, display_name: name },
    });
  }
  // Exercise login separately and use the real session cookie for REST and WebSocket.
  const response = await request("/api/v1/auth/login", 200, { method: "POST", body: credentials });
  const cookie = response.headers.getSetCookie()
    .find((value) => value.startsWith("access_token="))?.split(";", 1)[0];
  assert.ok(cookie, "Password login did not provide an access cookie");
  const { id } = await response.json();
  assert.ok(uuid.test(id), "Login did not return the expected user ID");
  return { id, cookie };
}

function waitForFrame(socket, type) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => finish(new Error(`Waiting for ${type} timed out`)), 7000);
    function finish(error, event) {
      clearTimeout(timer);
      socket.removeEventListener("message", onMessage);
      socket.removeEventListener("error", onError);
      socket.removeEventListener("close", onError);
      if (error) reject(error);
      else resolve(event);
    }
    function onError() {
      finish(new Error(`Socket closed or failed while waiting for ${type}`));
    }
    function onMessage({ data }) {
      try {
        const event = JSON.parse(data);
        finish(event.type === type ? undefined : new Error(`Unexpected frame while waiting for ${type}`), event);
      } catch {
        finish(new Error("Invalid WebSocket JSON"));
      }
    }
    socket.addEventListener("message", onMessage);
    socket.addEventListener("error", onError);
    socket.addEventListener("close", onError);
  });
}

async function connect(room, cookie) {
  const socket = new WebSocket(`ws://backend:8080/api/v1/rooms/${room}/ws`, {
    headers: { Cookie: cookie, Origin: origin },
  });
  try {
    assert.equal((await waitForFrame(socket, "connection.ready")).room_id, room);
    return socket;
  } catch (error) {
    socket.close();
    throw error;
  }
}

async function exchange(room, sender, recipient, body) {
  const sockets = [];
  try {
    sockets.push(await connect(room, sender.cookie));
    sockets.push(await connect(room, recipient.cookie));
    const requestId = randomUUID();
    const frames = Promise.all(sockets.map((socket) => waitForFrame(socket, "message.created")));
    sockets[0].send(JSON.stringify({ type: "message.send", request_id: requestId, body }));
    const [first, second] = await frames;
    for (const event of [first, second]) {
      assert.ok(event.request_id === requestId && event.room_id === room, "Wrong event correlation");
      const message = event.message;
      assert.ok(uuid.test(message.id) && message.room_id === room &&
        message.sender_id === sender.id && message.body === body, "Live message did not match");
    }
    assert.equal(first.message.id, second.message.id, "Peer and sender did not see the same message");
    return first.message.id;
  } finally {
    for (const socket of sockets) socket.close();
  }
}

async function checkHistory(room, cookie, expected) {
  const response = await request(`/api/v1/rooms/${room}/messages`, 200, { cookie });
  const history = await response.json();
  assert.ok(Array.isArray(history) && history.length === expected.length, "History length changed");
  for (const [id, senderId, body] of expected) {
    const matches = history.filter((item) =>
      item.id === id && item.room_id === room && item.sender_id === senderId && item.body === body);
    assert.equal(matches.length, 1, "Expected history message absent or duplicated");
  }
}

try {
  if (mode === "ready") {
    await ready();
  } else if (mode === "unavailable") {
    await unavailable();
  } else if (mode === "seed") {
    const alice = await authenticate("Alice", true);
    const bob = await authenticate("Bob", true);
    assert.notEqual(alice.id, bob.id, "Fixture accounts must be distinct");
    const response = await request("/api/v1/rooms", 201, {
      method: "POST", cookie: alice.cookie, body: { name: marker },
    });
    const { id: room } = await response.json();
    assert.ok(uuid.test(room), "Create room did not return an ID");
    await request(`/api/v1/rooms/${room}/members`, 204, { method: "POST", cookie: bob.cookie });
    const message = await exchange(room, alice, bob, originalText);
    await checkHistory(room, bob.cookie, [[message, alice.id, originalText]]);
    console.log(JSON.stringify({ room, message }));
  } else if (mode === "verify") {
    assert.ok(uuid.test(expectedRoom) && uuid.test(expectedMessage), "Baseline IDs are missing");
    const alice = await authenticate("Alice", false);
    const bob = await authenticate("Bob", false);
    const listing = await request("/api/v1/rooms", 200, { cookie: bob.cookie });
    assert.ok((await listing.json()).some(({ id, name }) => id === expectedRoom && name === marker),
      "Baseline room is missing from the user's room list");
    const original = [expectedMessage, alice.id, originalText];
    await checkHistory(expectedRoom, bob.cookie, [original]);
    const resumed = await exchange(expectedRoom, bob, alice, resumedText);
    await checkHistory(expectedRoom, alice.cookie, [original, [resumed, bob.id, resumedText]]);
  } else {
    throw new Error("Expected ready, unavailable, seed or verify");
  }
} catch (error) {
  // Redact error objects/causes and never print headers, fixtures or user secrets.
  console.error(error instanceof Error ? error.message : "Lab probe failed");
  process.exitCode = 1;
}
