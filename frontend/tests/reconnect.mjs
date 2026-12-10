import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { chromium } from "playwright";
import { expect } from "playwright/test";

const baseURL = process.env.RELAY_WEB_URL ?? "http://localhost:3000";
const suffix = randomUUID().slice(0, 8);
const room = `Reconexión ${suffix}`;
const browser = await chromium.launch(process.env.CHROMIUM_PATH
  ? { executablePath: process.env.CHROMIUM_PATH } : {});
try {
  const alice = await browser.newPage({ viewport: { width: 390, height: 844 } });
  const bob = await browser.newPage();
  let pageSocket;
  let serverSocket;
  let cut = false;
  let attempts = 0;

  // Cut Alice's transport only. Bob keeps a real connection to the same
  // Compose backend and can persist a message during the interruption.
  await alice.routeWebSocket("**/api/v1/rooms/*/ws", async (route) => {
    if (cut) {
      attempts += 1;
      await route.close({ code: 1011, reason: "CI simulated interruption" });
      return;
    }
    pageSocket = route;
    serverSocket = route.connectToServer();
  });

  await register(alice, "Alice");
  await alice.getByPlaceholder("Nueva sala").fill(room);
  await alice.getByRole("button", { name: "+", exact: true }).click();
  await expect(alice.getByRole("status")).toHaveText("Conectado", { timeout: 15_000 });

  await register(bob, "Bob");
  await bob.getByRole("button", { name: `# ${room}`, exact: true }).click();
  await expect(bob.getByRole("status")).toHaveText("Conectado", { timeout: 15_000 });

  await send(bob, "Mensaje en vivo antes del corte");
  await expect(alice.getByText("Mensaje en vivo antes del corte", { exact: true })).toHaveCount(1);

  const draft = "Borrador conservado durante el corte";
  await alice.getByRole("textbox", { name: "Mensaje" }).fill(draft);
  assert.ok(pageSocket && serverSocket);
  cut = true;
  await pageSocket.close({ code: 1011, reason: "CI simulated interruption" });
  await serverSocket.close({ code: 1011, reason: "CI simulated interruption" });
  await expect(alice.getByRole("status")).toHaveText("Reconectando…");
  await expect(alice.getByRole("button", { name: "Enviar" })).toBeDisabled();

  await send(bob, "Este mensaje se guardó mientras Alice estaba desconectada");
  await expect(bob.getByText("Este mensaje se guardó mientras Alice estaba desconectada", { exact: true })).toHaveCount(1);
  await expect(alice.getByText("Este mensaje se guardó mientras Alice estaba desconectada", { exact: true })).toHaveCount(0);

  await expect.poll(() => attempts).toBeGreaterThan(0);
  cut = false;
  await expect(alice.getByRole("status")).toHaveText("Conectado", { timeout: 15_000 });
  await expect(alice.getByText("Este mensaje se guardó mientras Alice estaba desconectada", { exact: true })).toHaveCount(1);
  await expect(alice.getByText("Mensaje en vivo antes del corte", { exact: true })).toHaveCount(1);
  await expect(alice.getByRole("textbox", { name: "Mensaje" })).toHaveValue(draft);
  await alice.getByRole("button", { name: "Enviar" }).click();
  await expect(bob.getByText(draft, { exact: true })).toHaveCount(1);
  console.log("PASS: automatic reconnect, persisted history without duplicates, preserved draft and delivery after recovery");
} finally {
  await browser.close();
}

async function register(page, name) {
  await page.goto(baseURL);
  await page.getByRole("button", { name: "Crear una cuenta nueva" }).click();
  await page.getByLabel("Email", { exact: true }).fill(`reconnect-${name.toLowerCase()}-${suffix}@example.com`);
  await page.getByLabel("Nombre", { exact: true }).fill(name);
  await page.getByLabel("Contrasena", { exact: true }).fill("fictional-ci-password");
  await page.getByRole("button", { name: "Crear cuenta", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Tus salas" })).toBeVisible({ timeout: 15_000 });
}

async function send(page, text) {
  await page.getByRole("textbox", { name: "Mensaje" }).fill(text);
  await page.getByRole("button", { name: "Enviar" }).click();
}
