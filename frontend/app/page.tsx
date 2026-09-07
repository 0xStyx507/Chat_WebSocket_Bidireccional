"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { createRoom, joinRoom, listMessages, listRooms, login, register as registerUser, websocketURL, type Message, type Room } from "../lib/api";
import { useSession } from "../stores/session";

const authSchema = z.object({
  email: z.string().email("Introduce un email valido"),
  displayName: z.string().optional(),
  password: z.string().min(8, "La contrasena debe tener al menos 8 caracteres"),
});

type AuthValues = z.infer<typeof authSchema>;

export default function HomePage() {
  const user = useSession((state) => state.user);
  return user ? <ChatWorkspace /> : <LoginScreen />;
}

function LoginScreen() {
  const setUser = useSession((state) => state.setUser);
  const [registerMode, setRegisterMode] = useState(false);
  const [error, setError] = useState("");
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<AuthValues>({ resolver: zodResolver(authSchema) });

  async function submit(values: AuthValues) {
    setError("");
    try {
      const result = registerMode
        ? await registerUser(values.email, values.displayName ?? "", values.password)
        : await login(values.email, values.password);
      setUser({ id: result.id, email: result.email, display_name: result.display_name });
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "No se pudo iniciar sesion");
    }
  }

  return (
    <main className="min-h-screen bg-paper px-6 py-8 text-ink md:px-12 md:py-12">
      <section className="mx-auto grid max-w-6xl gap-10 lg:grid-cols-[1.1fr_0.9fr] lg:items-center">
        <div>
          <p className="mb-5 text-sm font-semibold uppercase tracking-[0.25em] text-moss">Relay / MVP 0.1</p>
          <h1 className="max-w-3xl text-5xl font-semibold leading-[0.95] tracking-tight md:text-7xl">Conversaciones que no se pierden entre ventanas.</h1>
          <p className="mt-7 max-w-xl text-lg leading-8 text-ink/70">Salas persistentes, presencia en tiempo real y conexiones WebSocket autenticadas.</p>
        </div>
        <form onSubmit={handleSubmit(submit)} className="rounded-[2rem] border border-ink/10 bg-white p-7 shadow-[12px_12px_0_#d9d2c5] md:p-9">
          <p className="text-sm font-semibold uppercase tracking-[0.2em] text-coral">Bienvenido</p>
          <h2 className="mt-3 text-3xl font-semibold tracking-tight">{registerMode ? "Crea tu cuenta" : "Entra a tus salas"}</h2>
          <label className="mt-8 block text-sm font-medium">Email<input {...register("email")} type="email" autoComplete="email" className="mt-2 w-full rounded-xl border border-ink/15 px-4 py-3 outline-none focus:border-coral" /></label>
          {errors.email && <p className="mt-1 text-xs text-coral">{errors.email.message}</p>}
          {registerMode && <><label className="mt-5 block text-sm font-medium">Nombre<input {...register("displayName")} autoComplete="name" className="mt-2 w-full rounded-xl border border-ink/15 px-4 py-3 outline-none focus:border-coral" /></label>{errors.displayName && <p className="mt-1 text-xs text-coral">{errors.displayName.message}</p>}</>}
          <label className="mt-5 block text-sm font-medium">Contrasena<input {...register("password")} type="password" autoComplete="current-password" className="mt-2 w-full rounded-xl border border-ink/15 px-4 py-3 outline-none focus:border-coral" /></label>
          {errors.password && <p className="mt-1 text-xs text-coral">{errors.password.message}</p>}
          {error && <p className="mt-5 rounded-xl bg-coral/10 px-4 py-3 text-sm text-coral">{error}</p>}
          <button disabled={isSubmitting} className="mt-7 w-full rounded-xl bg-ink px-5 py-3 font-semibold text-white transition hover:bg-moss disabled:cursor-wait disabled:opacity-60">{isSubmitting ? "Procesando..." : registerMode ? "Crear cuenta" : "Iniciar sesion"}</button>
          <button type="button" onClick={() => { setRegisterMode((current) => !current); setError(""); }} className="mt-5 w-full text-sm text-moss hover:underline">{registerMode ? "Ya tengo una cuenta" : "Crear una cuenta nueva"}</button>
        </form>
      </section>
    </main>
  );
}

function ChatWorkspace() {
  const user = useSession((state) => state.user);
  const clear = useSession((state) => state.clear);
  const [rooms, setRooms] = useState<Room[]>([]);
  const [activeRoom, setActiveRoom] = useState<Room | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [draft, setDraft] = useState("");
  const [newRoom, setNewRoom] = useState("");
  const [error, setError] = useState("");
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    listRooms().then(setRooms).catch((reason) => setError(reason instanceof Error ? reason.message : "No se pudieron cargar las salas"));
  }, []);

  useEffect(() => {
    if (!activeRoom) return;
    let socket: WebSocket | undefined;
    listMessages(activeRoom.id).then(setMessages).catch(() => setMessages([]));
    socket = new WebSocket(websocketURL(activeRoom.id));
    socketRef.current = socket;
    socket.onmessage = (event) => {
      const payload = JSON.parse(event.data) as { type: string; message?: Message };
      if (payload.type === "message.created" && payload.message) setMessages((current) => [...current, payload.message!]);
    };
    socket.onerror = () => setError("La conexion en tiempo real no esta disponible");
    return () => {
      socket?.close();
      socketRef.current = null;
    };
  }, [activeRoom]);

  async function addRoom(event: React.FormEvent) {
    event.preventDefault();
    if (!newRoom.trim()) return;
    try {
      const room = await createRoom(newRoom.trim());
      setRooms((current) => [room, ...current]);
      setNewRoom("");
      setActiveRoom(room);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "No se pudo crear la sala");
    }
  }

  async function selectRoom(room: Room) {
    try {
      await joinRoom(room.id);
      setActiveRoom(room);
      setError("");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "No se pudo acceder a la sala");
    }
  }

  function sendMessage(event: React.FormEvent) {
    event.preventDefault();
    if (!activeRoom || !draft.trim()) return;
    if (socketRef.current?.readyState !== WebSocket.OPEN) {
      setError("La sala aun esta conectando");
      return;
    }
    socketRef.current.send(JSON.stringify({ type: "message.send", body: draft.trim() }));
    setDraft("");
  }

  return (
    <main className="min-h-screen bg-paper p-4 text-ink md:p-8">
      <section className="mx-auto grid min-h-[calc(100vh-4rem)] max-w-7xl overflow-hidden rounded-[2rem] border border-ink/10 bg-white shadow-[12px_12px_0_#d9d2c5] md:grid-cols-[280px_1fr]">
        <aside className="border-b border-ink/10 bg-ink p-5 text-white md:border-b-0 md:border-r">
          <div className="flex items-start justify-between"><div><p className="text-xs uppercase tracking-[0.2em] text-white/50">Relay</p><h1 className="mt-2 text-xl font-semibold">Tus salas</h1></div><button onClick={clear} className="text-xs text-white/50 hover:text-white">Salir</button></div>
          <form onSubmit={addRoom} className="mt-8 flex gap-2"><input value={newRoom} onChange={(event) => setNewRoom(event.target.value)} placeholder="Nueva sala" className="min-w-0 flex-1 rounded-lg bg-white/10 px-3 py-2 text-sm outline-none placeholder:text-white/40" /><button className="rounded-lg bg-coral px-3 text-lg">+</button></form>
          <div className="mt-8 space-y-2">{rooms.map((room) => <button key={room.id} onClick={() => selectRoom(room)} className={`w-full rounded-xl px-3 py-3 text-left text-sm transition ${activeRoom?.id === room.id ? "bg-coral text-white" : "text-white/65 hover:bg-white/10 hover:text-white"}`}># {room.name}</button>)}{rooms.length === 0 && <p className="text-sm text-white/40">Crea la primera sala.</p>}</div>
        </aside>
        <div className="flex min-h-[600px] flex-col">
          <header className="border-b border-ink/10 px-6 py-5"><p className="text-xs uppercase tracking-[0.2em] text-moss">{user?.display_name}</p><h2 className="mt-1 text-xl font-semibold">{activeRoom ? `# ${activeRoom.name}` : "Selecciona una sala"}</h2></header>
          <div className="flex-1 space-y-4 overflow-y-auto bg-paper/50 p-6">{messages.map((message) => <div key={message.id} className={`max-w-[80%] rounded-2xl p-4 text-sm ${message.sender_id === user?.id ? "ml-auto bg-coral text-white" : "bg-ink/5"}`}>{message.body}</div>)}{activeRoom && messages.length === 0 && <p className="text-sm text-ink/40">Todavia no hay mensajes.</p>}</div>
          <form onSubmit={sendMessage} className="flex gap-3 border-t border-ink/10 p-5"><input disabled={!activeRoom} value={draft} onChange={(event) => setDraft(event.target.value)} placeholder={activeRoom ? "Escribe un mensaje..." : "Selecciona una sala"} className="flex-1 rounded-xl border border-ink/15 px-4 py-3 text-sm outline-none focus:border-coral disabled:bg-ink/5" /><button disabled={!activeRoom || !draft.trim()} className="rounded-xl bg-ink px-5 py-3 text-sm font-semibold text-white disabled:opacity-40">Enviar</button></form>
          {error && <p className="px-5 pb-4 text-sm text-coral">{error}</p>}
        </div>
      </section>
    </main>
  );
}
