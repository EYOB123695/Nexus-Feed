/** Calls an account endpoint through this site. Throws an Error with a message meant for the user. */
export async function request<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    cache: 'no-store',
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => null);

  // A proxy error page is not JSON, so fall back to a general message.
  const data = res?.status === 204 ? {} : await res?.json().catch(() => null);
  if (!res?.ok || !data) {
    throw new Error(data?.error ?? 'The server could not be reached. Try again in a minute.');
  }
  return data;
}
