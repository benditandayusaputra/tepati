import { fail, type RequestEvent } from '@sveltejs/kit';
import { callApi, fieldErrorsOf, jsonBody, type ApiResult } from './api';

export interface FormFailure {
  message: string;
  errors: Record<string, string>;
  values: Record<string, string>;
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

export function failFrom(result: ApiResult<unknown>, values: Record<string, string> = {}) {
  return fail<FormFailure>(result.status, {
    message: result.envelope.message,
    errors: fieldErrorsOf(result.envelope),
    values,
  });
}
