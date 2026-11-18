import { fail, type RequestEvent } from '@sveltejs/kit';
import { callApi, fieldErrorsOf, jsonBody, type ApiResult } from './api';

export interface FormFailure {
  message: string;
  errors: Record<string, string>;
  values: Record<string, string>;
  section?: string;
  status: number;
}

export function text(form: FormData, name: string): string {
  const value = form.get(name);
  return typeof value === 'string' ? value : '';
}

export function postJson<T>(
  event: RequestEvent,
  path: string,
  body: unknown,
): Promise<ApiResult<T>> {
  return callApi<T>(event, { method: 'POST', path, body: jsonBody(body) });
}

export function sendJson<T>(
  event: RequestEvent,
  request: { method: 'PUT' | 'PATCH' | 'DELETE'; path: string; body?: unknown },
): Promise<ApiResult<T>> {
  const body = request.body === undefined ? undefined : jsonBody(request.body);
  return callApi<T>(event, { method: request.method, path: request.path, body });
}

export function texts(form: FormData, name: string): string[] {
  return form.getAll(name).filter((value): value is string => typeof value === 'string');
}

export function optionalNumber(form: FormData, name: string): number | null {
  const value = text(form, name).trim();
  return value === '' ? null : Number(value);
}

export function failFrom(
  result: ApiResult<unknown>,
  values: Record<string, string> = {},
  section?: string,
) {
  return fail<FormFailure>(result.status, {
    message: result.envelope.message,
    errors: fieldErrorsOf(result.envelope),
    values,
    section,
    status: result.status,
  });
}
