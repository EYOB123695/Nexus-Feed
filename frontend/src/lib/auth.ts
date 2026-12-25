export interface User {
  email: string;
}

async function request(path: string, init?: RequestInit): Promise<{ user: User | null }> {
  const res = await fetch(`/api/auth/${path}`, { cache: 'no-store', ...init });
  if (res.status === 204) return { user: null };

  // A proxy error page is not JSON, so fall back to a general message.
  const body = await res.json().catch(() => null);
  if (!res.ok || !body) {
    throw new Error(body?.error ?? 'The server could not be reached. Try again in a minute.');
  }
  return body;
}

export type AuthAction = 'login' | 'signup';

export const fetchSession = async () => (await request('me')).user;

export const authenticate = async (action: AuthAction, email: string, password: string) =>
  (
    await request(action, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password }),
    })
  ).user;

export const logOut = () => request('logout', { method: 'POST' });
