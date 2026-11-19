import { optionalNumber, text, texts } from './forms';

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

export interface OrgRequest {
  method: 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  path: string;
  body?: unknown;
}

export function baseRequests(form: FormData): OrgRequest[] {
  const latitude = optionalNumber(form, 'latitude');
  const longitude = optionalNumber(form, 'longitude');
  const logoFileID = text(form, 'logo_file_id');
  const requests: OrgRequest[] = [{ method: 'PATCH', path: '/orgs/mine', body: baseValues(form) }];
  if (latitude !== null && longitude !== null) {
    requests.push({ method: 'PUT', path: '/orgs/mine/location', body: { latitude, longitude } });
  }
  if (logoFileID) {
    requests.push({ method: 'PUT', path: '/orgs/mine/logo', body: { file_id: logoFileID } });
  }
  return requests;
}

export function photoRequests(form: FormData): OrgRequest[] {
  const removals = texts(form, 'removed_photo').map((id): OrgRequest => ({
    method: 'DELETE',
    path: `/orgs/mine/photos/${encodeURIComponent(id)}`,
  }));
  const additions = texts(form, 'added_photo').map((id): OrgRequest => ({
    method: 'POST',
    path: '/orgs/mine/photos',
    body: { file_id: id },
  }));
  return [...removals, ...additions];
}
