import { create } from "zustand";
import type { User } from "../lib/api";

type SessionState = {
  user: User | null;
  setUser: (user: User) => void;
  clear: () => void;
};

export const useSession = create<SessionState>((set) => ({
  user: null,
  setUser: (user) => set({ user }),
  clear: () => set({ user: null }),
}));
