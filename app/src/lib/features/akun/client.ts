export interface ApiError {
  code: string;
  message: string;
  fields: Record<string, string>;
}

export type Result<T> = { ok: true; value: T } | { ok: false; error: ApiError };

interface Envelope<T> {
  code: string;
  message: string;
  data?: T;
  errors?: { field: string; message: string }[];
}

const NETWORK_ERROR: ApiError = {
  code: 'SERVICE_UNAVAILABLE',
  message: 'Layanan sedang sibuk. Coba lagi sebentar lagi.',
  fields: {},
};

export async function requestApi<T>(
  method: string,
  path: string,
  body?: unknown,
): Promise<Result<T>> {
  const response = await send(method, path, body);
  if (!response) return { ok: false, error: NETWORK_ERROR };
  const envelope = await readEnvelope<T>(response);
  if (!envelope) return { ok: false, error: NETWORK_ERROR };
  if (!response.ok) return { ok: false, error: toApiError(envelope) };
  return { ok: true, value: envelope.data as T };
}

async function send(method: string, path: string, body: unknown): Promise<Response | null> {
  try {
    return await fetch(`/api${path}`, {
      method,
      headers: { 'content-type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    return null;
  }
}

async function readEnvelope<T>(response: Response): Promise<Envelope<T> | null> {
  try {
    return (await response.json()) as Envelope<T>;
  } catch {
    return null;
  }
}

function toApiError(envelope: Envelope<unknown>): ApiError {
  const fields = Object.fromEntries(
    (envelope.errors ?? []).map((item) => [item.field, item.message]),
  );
  return { code: envelope.code, message: envelope.message, fields };
}
