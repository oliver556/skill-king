export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code: string,
    readonly detail: string,
  ) {
    super(detail ? `${message}: ${detail}` : message);
    this.name = "ApiError";
  }
}

export async function fetchJson<T>(path: string, init?: RequestInit): Promise<T> {
  const response = init ? await fetch(`/api${path}`, init) : await fetch(`/api${path}`);
  if (!response.ok) {
    const fallback = `Request failed: ${response.status}`;
    let payload: { error?: { code?: string; message?: string; detail?: string } } | undefined;
    try {
      payload = await response.json() as { error?: { code?: string; message?: string; detail?: string } };
    } catch {
      payload = undefined;
    }
    const message = payload?.error?.message?.trim();
    const detail = payload?.error?.detail?.trim();
    const code = payload?.error?.code?.trim();
    if (message) throw new ApiError(message, response.status, code ?? "", detail ?? "");
    throw new Error(fallback);
  }
  return response.json() as Promise<T>;
}
