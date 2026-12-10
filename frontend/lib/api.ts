const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export type User = {
  id: string;
  email: string;
  display_name: string;
};

export type Room = {
  id: string;
  name: string;
  created_by: string;
  created_at: string;
};

export type Message = {
  id: string;
  room_id: string;
  sender_id: string;
  body: string;
  created_at: string;
};

type AuthResponse = User & { token: string };

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(`${API_URL}${path}`, {
    ...init,
    credentials: "include",
    headers: { "Content-Type": "application/json", ...init.headers },
  });
  if (!response.ok) {
    const error = (await response.json().catch(() => null)) as { message?: string } | null;
    throw new Error(error?.message ?? "No se pudo completar la solicitud");
  }
  return response.status === 204 ? (undefined as T) : response.json();
}

export function login(email: string, password: string) {
  return request<AuthResponse>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export function register(email: string, displayName: string, password: string) {
  return request<AuthResponse>("/api/v1/auth/register", {
    method: "POST",
    body: JSON.stringify({ email, display_name: displayName, password }),
  });
}

export function listRooms() {
  return request<Room[]>("/api/v1/rooms");
}

export function createRoom(name: string) {
  return request<Room>("/api/v1/rooms", {
    method: "POST",
    body: JSON.stringify({ name }),
  });
}

export function joinRoom(roomID: string) {
  return request<void>(`/api/v1/rooms/${roomID}/members`, { method: "POST" });
}

export function listMessages(roomID: string, signal?: AbortSignal) {
  return request<Message[]>(`/api/v1/rooms/${roomID}/messages?limit=50`, { signal });
}

export function websocketURL(roomID: string) {
  const base = process.env.NEXT_PUBLIC_WS_URL ?? "ws://localhost:8080";
  return `${base}/api/v1/rooms/${roomID}/ws`;
}
