export type SortDirection = 'ascending' | 'descending';

export interface TableSort {
  key: string;
  direction: SortDirection;
}

export interface TableColumn {
  key: string;
  label: string;
  isNumeric?: boolean;
}

export type CellTone = 'aman' | 'peringatan' | 'bahaya';

export interface TableRow {
  key: string;
  cells: Record<string, string>;
  sortValues?: Record<string, number | string>;
  href?: string;
  tones?: Record<string, CellTone>;
  imageFileID?: string | null;
}

export interface TablePage<T = TableRow> {
  rows: T[];
  page: number;
  pageCount: number;
}

const LOCALE = 'id-ID';
const DIRECTION_FACTOR: Record<SortDirection, number> = { ascending: 1, descending: -1 };

export function sortRows(rows: TableRow[], sort: TableSort | null): TableRow[] {
  if (!sort) return [...rows];
  const factor = DIRECTION_FACTOR[sort.direction];
  return rows.toSorted(
    (a, b) => factor * compareValues(sortValueOf(a, sort.key), sortValueOf(b, sort.key)),
  );
}

export function filterRows(rows: TableRow[], query: string): TableRow[] {
  const needle = query.trim().toLocaleLowerCase(LOCALE);
  if (needle === '') return rows;
  return rows.filter((row) =>
    Object.values(row.cells).some((cell) => cell.toLocaleLowerCase(LOCALE).includes(needle)),
  );
}

export function pageOf<T>(rows: T[], page: number, size: number): TablePage<T> {
  const pageCount = Math.max(1, Math.ceil(rows.length / size));
  const current = Math.min(Math.max(1, page), pageCount);
  const start = (current - 1) * size;
  return { rows: rows.slice(start, start + size), page: current, pageCount };
}

export function nextSort(current: TableSort | null, key: string): TableSort {
  if (current?.key !== key) return { key, direction: 'ascending' };
  return { key, direction: current.direction === 'ascending' ? 'descending' : 'ascending' };
}

function sortValueOf(row: TableRow, key: string): number | string {
  return row.sortValues?.[key] ?? row.cells[key] ?? '';
}

function compareValues(a: number | string, b: number | string): number {
  if (typeof a === 'number' && typeof b === 'number') return a - b;
  return String(a).localeCompare(String(b), LOCALE);
}
