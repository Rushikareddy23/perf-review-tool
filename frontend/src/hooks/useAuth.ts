import { create } from "zustand";

import { auth } from "@/api/endpoints";
import type { User } from "@/types";

interface AuthState {
  accessToken: string | null;
  user: User | null;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
  bootstrap: () => Promise<void>;
}

const KEY = "perf-review-auth";

const stored = (() => {
  try { const raw = sessionStorage.getItem(KEY); return raw ? JSON.parse(raw) : null; } catch { return null; }
})();

export const useAuth = create<AuthState>((set, get) => ({
  accessToken: stored?.accessToken ?? null,
  user: stored?.user ?? null,
  loading: false,

  login: async (email, password) => {
    set({ loading: true });
    try {
      const { data } = await auth.login(email, password);
      const blob = { accessToken: data.access, user: data.user };
      sessionStorage.setItem(KEY, JSON.stringify(blob));
      set(blob);
    } finally {
      set({ loading: false });
    }
  },

  logout: () => {
    sessionStorage.removeItem(KEY);
    set({ accessToken: null, user: null });
  },

  bootstrap: async () => {
    if (!get().accessToken) return;
    try {
      const me = await auth.me();
      set({ user: me.data });
    } catch {
      get().logout();
    }
  },
}));
