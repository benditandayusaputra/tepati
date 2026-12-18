import type { GeoPoint, SearchView } from './types';

export const VIEW_PARAM = 'tampilan';
export const MAP_VIEW: SearchView = 'peta';
export const LIST_VIEW: SearchView = 'daftar';
export const DEVICE_ORIGIN = 'perangkat';
const COORDINATE_DIGITS = 3;
const NON_FILTER_PARAMS = [VIEW_PARAM, 'asal', 'lat', 'lng', 'cursor', 'sort'];
const UNSET_VALUES = ['', '0'];

export interface PageUrl {
  pathname: string;
  searchParams: { get(name: string): string | null; toString(): string };
}

export function viewOf(url: PageUrl): SearchView {
  return url.searchParams.get(VIEW_PARAM) === MAP_VIEW ? MAP_VIEW : LIST_VIEW;
}

export function hrefWith(url: PageUrl, changes: Record<string, string | null>): string {
  const query = new URLSearchParams(url.searchParams.toString());
  query.delete('cursor');
  for (const [key, value] of Object.entries(changes)) {
    if (value === null || value === '') query.delete(key);
    else query.set(key, value);
  }
  const search = query.toString();
  return search ? `${url.pathname}?${search}` : url.pathname;
}

export function hasActiveFilter(url: PageUrl): boolean {
  const query = new URLSearchParams(url.searchParams.toString());
  return [...query].some(
    ([key, value]) => !UNSET_VALUES.includes(value) && !NON_FILTER_PARAMS.includes(key),
  );
}

export function pointHref(url: PageUrl, point: GeoPoint): string {
  return hrefWith(url, {
    asal: DEVICE_ORIGIN,
    lat: point.latitude.toFixed(COORDINATE_DIGITS),
    lng: point.longitude.toFixed(COORDINATE_DIGITS),
  });
}

export function businessOriginHref(url: PageUrl): string {
  return hrefWith(url, { asal: null, lat: null, lng: null });
}

export function originOf(url: PageUrl): GeoPoint | null {
  if (url.searchParams.get('asal') !== DEVICE_ORIGIN) return null;
  const latitude = Number.parseFloat(url.searchParams.get('lat') ?? '');
  const longitude = Number.parseFloat(url.searchParams.get('lng') ?? '');
  if (!Number.isFinite(latitude) || !Number.isFinite(longitude)) return null;
  return { latitude, longitude };
}

export function originLabel(url: PageUrl, isSignedIn: boolean): string {
  if (originOf(url)) return 'Jarak dihitung dari titik yang Anda pilih.';
  if (isSignedIn) return 'Jarak dihitung dari lokasi usaha di profil Anda.';
  return 'Pilih titik asal agar jarak ke setiap mitra terlihat.';
}

export function joinHref(target: string, isSignedIn: boolean): string {
  return isSignedIn ? target : `/masuk?ke=${encodeURIComponent(target)}`;
}

export function photoSrc(fileID: string): string {
  return `/api/files/${fileID}`;
}

export function whatsappHref(number: string, message: string): string {
  return `https://wa.me/${number}?text=${encodeURIComponent(message)}`;
}

export interface SearchOutcome {
  radius_km: number;
  is_radius_wider: boolean;
  needs_origin: boolean;
}

export function noticesOf(outcome: SearchOutcome, isSignedIn: boolean): string[] {
  const notices: string[] = [];
  if (outcome.needs_origin && isSignedIn) {
    notices.push('Lokasi usaha Anda belum diisi. Atur di halaman usaha, atau pilih titik di peta.');
  }
  if (outcome.is_radius_wider) {
    const radius = outcome.radius_km === 0 ? 'semua jarak' : `${outcome.radius_km} km`;
    notices.push(`Hasil di jarak itu kurang dari lima, jadi pencarian diperluas sampai ${radius}.`);
  }
  return notices;
}

export function forwardedQuery(url: PageUrl, names: string[]): string {
  const query = new URLSearchParams();
  for (const name of names) {
    const value = url.searchParams.get(name);
    if (value) query.set(name, value);
  }
  return query.toString();
}

export function nextPageHref(url: PageUrl, cursor: string): string | null {
  if (!cursor) return null;
  const query = new URLSearchParams(url.searchParams.toString());
  query.set('cursor', cursor);
  return `${url.pathname}?${query.toString()}`;
}

export function isSameOriginReferrer(referrer: string, origin: string): boolean {
  if (!referrer) return false;
  try {
    return new URL(referrer).origin === origin;
  } catch {
    return false;
  }
}

export function homeHrefOf(isSignedIn: boolean): string {
  return isSignedIn ? '/app' : '/';
}
