export async function fetchJson<T>(path: string, init?: RequestInit): Promise<T> {
  const response = init ? await fetch(`/api${path}`, init) : await fetch(`/api${path}`);
  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`);
  }
  return response.json() as Promise<T>;
}
