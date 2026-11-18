import { pageHref } from './dates';

export type FilterValues = Record<string, string>;

export type ListResult<T> =
  | { ok: true; data: T; nextCursor: string | null }
  | { ok: false; message: string; field: string | null };

export interface Paging {
  filters: FilterValues;
  pathname: string;
}

export interface PagingHrefs {
  next: string | null;
  first: string | null;
}

export const ALL_ROWS = Number.MAX_SAFE_INTEGER;
export const CURSOR_PARAM = 'cursor';
export const MAX_QUERY_LENGTH = 100;

const LOCALE = 'id-ID';
const API_PARAM_NAMES: Record<string, string> = { dari: 'from', sampai: 'to' };

export function filtersOf(url: URL, names: readonly string[]): FilterValues {
  return Object.fromEntries(names.map((name) => [name, url.searchParams.get(name)?.trim() ?? '']));
}

export function withQuery(path: string, filters: FilterValues): string {
  const query = new URLSearchParams(Object.entries(filters).filter(([, value]) => value !== ''));
  const text = query.toString();
  return text === '' ? path : `${path}?${text}`;
}

export function toApiQuery(filters: FilterValues): FilterValues {
  return Object.fromEntries(
    Object.entries(filters).map(([name, value]) => [API_PARAM_NAMES[name] ?? name, value]),
  );
}

export function isFiltered(filters: FilterValues): boolean {
  return Object.entries(filters).some(([name, value]) => name !== CURSOR_PARAM && value !== '');
}

export function firstPageHref(paging: Paging): string {
  return withQuery(paging.pathname, { ...paging.filters, [CURSOR_PARAM]: '' });
}

export function pagingHrefs(paging: Paging, nextCursor: string | null): PagingHrefs {
  return {
    next: nextCursor ? pageHref(paging.filters, nextCursor) : null,
    first: paging.filters[CURSOR_PARAM] ? firstPageHref(paging) : null,
  };
}

export function mapList<T, U>(result: ListResult<T>, map: (data: T) => U): ListResult<U> {
  return result.ok ? { ...result, data: map(result.data) } : result;
}

export function rowsOf<T>(items: T[]): ListResult<T[]> {
  return { ok: true, data: items, nextCursor: null };
}

export function matchesText(values: string[], query: string): boolean {
  const needle = query.trim().toLocaleLowerCase(LOCALE);
  return needle === '' || values.some((value) => value.toLocaleLowerCase(LOCALE).includes(needle));
}
