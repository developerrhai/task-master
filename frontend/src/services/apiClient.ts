// The ONLY HTTP entry point of the app.
import { env } from '@/config/env';
import { session } from '@/lib/session';

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields: Record<string, string> | null,
  ) {
    super(message);
  }
  /** Title plus any field messages, for the dialog error line. */
  get detail(): string {
    return this.fields ? Object.values(this.fields).join(' ') : this.message;
  }
}

async function toError(res: Response): Promise<ApiError> {
  const b = await res.json().catch(() => ({}));
  return new ApiError(res.status, b.code ?? 'UNKNOWN', b.title ?? 'Something went wrong.', b.fields ?? null);
}

let refreshing: Promise<boolean> | null = null;

/** Single-flight refresh from the HttpOnly cookie; resolves true when a new access token is stored. */
export function refreshSession(): Promise<boolean> {
  refreshing ??= fetch(`${env.API_URL}/auth/refresh`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'X-Requested-With': 'rhai' },
    signal: AbortSignal.timeout(30_000),
  })
    .then(async (r) => {
      // Only a rejected cookie means "signed out"; a server fault must not log people out.
      if (r.status >= 500) throw await toError(r);
      if (!r.ok) return false;
      session.getState().signIn((await r.json()).data);
      return true;
    })
    .finally(() => {
      refreshing = null;
    });
  return refreshing;
}

async function send(path: string, init: RequestInit, retry = true): Promise<Response> {
  const token = session.getState().token;
  const headers = new Headers(init.headers);
  if (token) headers.set('Authorization', `Bearer ${token}`);
  if (path.startsWith('/auth')) headers.set('X-Requested-With', 'rhai');
  const res = await fetch(`${env.API_URL}${path}`, {
    ...init,
    headers,
    credentials: 'include',
    signal: AbortSignal.timeout(60_000),
  });
  if (res.ok) return res;
  const error = await toError(res);
  if (error.status === 401 && error.code === 'UNAUTHORIZED' && token && retry) {
    if (await refreshSession()) return send(path, init, false);
    session.getState().signOut();
  }
  throw error;
}

async function json<T>(method: string, path: string, body?: unknown): Promise<T> {
  const form = body instanceof FormData;
  const res = await send(path, {
    method,
    headers: body !== undefined && !form ? { 'Content-Type': 'application/json' } : undefined,
    body: body === undefined ? undefined : form ? body : JSON.stringify(body),
  });
  return res.status === 204 ? (undefined as T) : ((await res.json()).data as T);
}

export const http = {
  get: <T>(path: string) => json<T>('GET', path),
  post: <T = void>(path: string, body?: unknown) => json<T>('POST', path, body),
  put: <T = void>(path: string, body?: unknown) => json<T>('PUT', path, body),
  del: <T = void>(path: string) => json<T>('DELETE', path),
  blob: (path: string) => send(path, { method: 'GET' }).then((r) => r.blob()),
};
