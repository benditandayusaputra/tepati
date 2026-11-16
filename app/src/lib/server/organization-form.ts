import { text } from './forms';

export const BASE_FIELDS = [
  'name',
  'description',
  'whatsapp',
  'address',
  'province_code',
  'city_code',
  'district',
] as const;

export function baseValues(form: FormData): Record<string, string> {
  return Object.fromEntries(BASE_FIELDS.map((field) => [field, text(form, field)]));
}
