"use client";

import { useEffect, useRef, useState } from "react";
import { listMessages, websocketURL, type Message } from "./api";

type Status = "idle" | "connecting" | "connected" | "reconnecting" | "disconnected";
type Feed = { roomId: string; status: Status; messages: Message[]; historyFailed: boolean };

const retryDelays = [500, 1000, 2000, 4000, 8000];
const handshakeTimeout = 8000;

function mergeMessages(current: Message[], incoming: Message[]) {
  const byId = new Map(current.map((message) => [message.id, message]));
  for (const message of incoming) byId.set(message.id, message);
  return [...byId.values()].sort((a, b) =>
    Date.parse(a.created_at) - Date.parse(b.created_at) ||
    a.created_at.localeCompare(b.created_at) ||
    a.id.localeCompare(b.id),
  );
}

export function useRoomConnection(roomId?: string) {
  const [feed, setFeed] = useState<Feed>();
  const [generation, setGeneration] = useState(0);
  const readySocket = useRef<{ roomId: string; socket: WebSocket } | null>(null);

  useEffect(() => {
    if (!roomId) return;
    const id = roomId;
    let stopped = false;
    let attempt = 0;
    let socket: WebSocket | undefined;
    let timeout: ReturnType<typeof setTimeout> | undefined;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;
    let history: AbortController | undefined;

    function update(changes: Partial<Feed>) {
      if (!stopped) setFeed((current) => current?.roomId === id ? { ...current, ...changes } : current);
    }

    function append(incoming: Message[]) {
      if (!stopped) setFeed((current) => current?.roomId === id
        ? { ...current, messages: mergeMessages(current.messages, incoming) } : current);
    }

    function scheduleRetry() {
      if (stopped) return;
      const delay = retryDelays[attempt++];
      if (delay === undefined) {
        update({ status: "disconnected" });
        return;
      }
      update({ status: "reconnecting" });
      retryTimer = setTimeout(connect, delay);
    }

    function connect() {
      let connection: WebSocket;
      try {
        connection = new WebSocket(websocketURL(id));
      } catch {
        scheduleRetry();
        return;
      }
      socket = connection;
      timeout = setTimeout(() => connection.close(), handshakeTimeout);

      connection.onmessage = (event) => {
        if (stopped || connection !== socket) return;
        let payload: { type?: string; room_id?: string; message?: Message } | null;
        try {
          payload = JSON.parse(event.data);
        } catch {
          return;
        }
        if (payload?.room_id !== id) return;

        if (payload.type === "connection.ready" && readySocket.current?.socket !== connection) {
          clearTimeout(timeout);
          attempt = 0;
          readySocket.current = { roomId: id, socket: connection };
          update({ status: "connected", historyFailed: false });

          const controller = new AbortController();
          history = controller;
          // Keep live events received during the history fetch. Merge by ID
          // instead of replacing the visible feed with a stale snapshot.
          listMessages(id, controller.signal)
            .then((result) => { if (!controller.signal.aborted) append(result ?? []); })
            .catch(() => { if (!controller.signal.aborted) update({ historyFailed: true }); });
        } else if (payload.type === "message.created" && payload.message?.room_id === id) {
          append([payload.message]);
        }
      };

      // A failed WebSocket handshake emits close after error. Schedule only
      // from close so both events cannot create competing reconnect timers.
      connection.onclose = () => {
        if (stopped || connection !== socket) return;
        clearTimeout(timeout);
        history?.abort();
        if (readySocket.current?.socket === connection) readySocket.current = null;
        scheduleRetry();
      };
    }

    setFeed((current) => ({
      roomId: id,
      status: "connecting",
      messages: current?.roomId === id ? current.messages : [],
      historyFailed: false,
    }));
    connect();

    return () => {
      stopped = true;
      clearTimeout(timeout);
      clearTimeout(retryTimer);
      history?.abort();
      if (readySocket.current && readySocket.current.socket === socket) readySocket.current = null;
      socket?.close();
    };
  }, [roomId, generation]);

  const current = feed?.roomId === roomId ? feed : undefined;
  return {
    status: current?.status ?? (roomId ? "connecting" : "idle"),
    messages: current?.messages ?? [],
    historyFailed: current?.historyFailed ?? false,
    retry: () => setGeneration((previous) => previous + 1),
    send(body: string) {
      const connection = readySocket.current;
      if (!connection || connection.roomId !== roomId || connection.socket.readyState !== WebSocket.OPEN) return false;
      connection.socket.send(JSON.stringify({ type: "message.send", body }));
      return true;
    },
  };
}
