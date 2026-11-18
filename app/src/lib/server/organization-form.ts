import { text, texts } from './forms';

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

export function jastiperBody(form: FormData) {
  return {
    home_city_code: text(form, 'home_city_code'),
    frequent_city_codes: texts(form, 'frequent_city_codes'),
    categories: texts(form, 'categories'),
    bio: text(form, 'bio'),
  };
}
