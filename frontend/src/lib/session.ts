// The access token lives in memory only; the refresh token is an HttpOnly cookie.
import { create } from 'zustand';
import type { Me } from '@/types';

interface Session {
  token: string | null;
  user: Me | null;
  signIn: (s: { access_token: string; user: Me }) => void;
  signOut: () => void;
}

export const session = create<Session>((set) => ({
  token: null,
  user: null,
  signIn: (s) => set({ token: s.access_token, user: s.user }),
  signOut: () => set({ token: null, user: null }),
}));
