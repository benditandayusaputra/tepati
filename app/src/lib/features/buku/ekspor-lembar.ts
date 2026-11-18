import { formatLocalDate } from '#lib/domain/dates.ts';
import type { CellStyle, Sheet, SheetCell } from '#lib/domain/xlsx.ts';
import type { PeriodRange } from './period';
import type { ReportRow } from './types';

export interface ExportMeta {
  businessName: string;
  period: PeriodRange;
  today: string;
}

export const HEAD_ROWS = 3;
const PERMIL = 1000;

export function cell(value: string | number, style: CellStyle): SheetCell {
  return { value, style };
}

export const text = (value: string): SheetCell => cell(value, 'text');
export const rupiah = (value: number): SheetCell => cell(value, 'rupiah');
export const integer = (value: number): SheetCell => cell(value, 'integer');
export const percent = (permil: number): SheetCell => cell(permil / PERMIL, 'percent');
export const heading = (value: string): SheetCell => cell(value, 'heading');
export const totalText = (value: string): SheetCell => cell(value, 'totalText');
export const totalRupiah = (value: number): SheetCell => cell(value, 'totalRupiah');

export function periodNote(meta: ExportMeta): string {
  const range = `${formatLocalDate(meta.period.from)} sampai ${formatLocalDate(meta.period.to)}`;
  return `Periode ${range}. Dibuat dari Tepati pada ${formatLocalDate(meta.today)}.`;
}

export interface SheetHead {
  name: string;
  title: string;
  note: string;
  headers: string[];
  widths: number[];
}

export function sheetOf(head: SheetHead, rows: SheetCell[][]): Sheet {
  return {
    name: head.name,
    columnWidths: head.widths,
    frozenRows: HEAD_ROWS,
    rows: [
      [cell(head.title, 'title')],
      [cell(head.note, 'note')],
      head.headers.map((header) => cell(header, 'header')),
      ...rows,
    ],
  };
}

export function reportRows(
  rows: ReportRow[],
  total?: { label: string; amount: number },
): SheetCell[][] {
  const body = rows.map((row) => [text(row.name), rupiah(row.amount)]);
  return total ? [...body, [totalText(total.label), totalRupiah(total.amount)]] : body;
}
