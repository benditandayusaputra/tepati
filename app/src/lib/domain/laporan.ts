import { percentLabel } from './consignment';
import { formatLocalDate, formatLocalMonth } from './dates';
import { formatRupiah, formatThousands } from './rupiah';
import type { TableColumn, TableRow } from './tabel';
import { sheetName, type CellStyle, type SheetCell, type Workbook } from './xlsx';

export type ValueKind = 'text' | 'date' | 'month' | 'count' | 'rupiah' | 'bps' | 'hours';
export type ReportTone = 'umum' | 'peringatan' | 'bahaya';
export type BlockSpan = 'full' | 'half';
export type CellValue = string | number;

export interface ReportColumn {
  key: string;
  label: string;
  kind: ValueKind;
}

export interface ReportRow {
  key: string;
  values: Record<string, CellValue>;
}

export interface ReportBlock {
  key: string;
  title: string;
  note: string;
  columns: ReportColumn[];
  rows: ReportRow[];
  total: ReportRow | null;
  emptyMessage: string;
  span: BlockSpan;
}

export interface ReportKpi {
  key: string;
  label: string;
  value: number | null;
  kind: ValueKind;
  caption: string;
  tone: ReportTone;
}

export interface ReportSheet {
  name: string;
  title: string;
  subtitle: string;
  lead: string;
  kpis: ReportKpi[];
  blocks: ReportBlock[];
}

const NONE_LABEL = 'Belum ada';
const SUMMARY_TITLE = 'Ringkasan';
const SUMMARY_HEADERS = ['Angka', 'Nilai', 'Keterangan'];
const HOURS_PER_DAY = 24;
const BPS_WHOLE = 10_000;
const WIDTH_PADDING = 2;
const MIN_WIDTH = 10;
const MAX_WIDTH = 48;
const NUMERIC_KINDS: ReadonlySet<ValueKind> = new Set(['count', 'rupiah', 'bps', 'hours']);

const ISO_CALENDAR = /^\d{4}-\d{2}(-\d{2})?$/;

function calendarLabel(format: (iso: string) => string): (value: CellValue) => string {
  return (value) => (ISO_CALENDAR.test(String(value)) ? format(String(value)) : String(value));
}

const FORMATTERS: Record<ValueKind, (value: CellValue) => string> = {
  text: String,
  date: calendarLabel(formatLocalDate),
  month: calendarLabel(formatLocalMonth),
  count: (value) => formatThousands(Number(value)),
  rupiah: (value) => formatRupiah(Number(value)),
  bps: (value) => percentLabel(Number(value)),
  hours: (value) => durationLabel(Number(value)),
};

const STYLE_OF_KIND: Record<ValueKind, CellStyle> = {
  text: 'text',
  date: 'text',
  month: 'text',
  count: 'integer',
  hours: 'integer',
  rupiah: 'rupiah',
  bps: 'percent',
};

const TOTAL_STYLE_OF_KIND: Record<ValueKind, CellStyle> = {
  text: 'totalText',
  date: 'totalText',
  month: 'totalText',
  count: 'totalInteger',
  hours: 'totalInteger',
  rupiah: 'totalRupiah',
  bps: 'totalPercent',
};

export function formatValue(value: CellValue | null, kind: ValueKind): string {
  return value === null ? NONE_LABEL : FORMATTERS[kind](value);
}

export function durationLabel(hours: number): string {
  if (hours < HOURS_PER_DAY) return `${hours} jam`;
  const days = Math.floor(hours / HOURS_PER_DAY);
  const rest = hours % HOURS_PER_DAY;
  return rest === 0 ? `${days} hari` : `${days} hari ${rest} jam`;
}

export function rangeLabel(period: { from: string; to: string }): string {
  const from = formatLocalDate(period.from);
  return period.from === period.to ? from : `${from} sampai ${formatLocalDate(period.to)}`;
}

export function tableOf(block: ReportBlock): { columns: TableColumn[]; rows: TableRow[] } {
  return {
    columns: block.columns.map((column) => ({
      key: column.key,
      label: column.label,
      isNumeric: NUMERIC_KINDS.has(column.kind),
    })),
    rows: block.rows.map((row) => ({
      key: row.key,
      cells: Object.fromEntries(
        block.columns.map((column) => [
          column.key,
          formatValue(row.values[column.key] ?? null, column.kind),
        ]),
      ),
      sortValues: row.values,
    })),
  };
}

interface SheetLine {
  cells: SheetCell[];
  texts: string[];
}

const BLANK: SheetLine = { cells: [], texts: [] };

function unmeasured(value: string, style: CellStyle): SheetLine {
  return { cells: [{ value, style }], texts: [] };
}

function valueCell(
  value: CellValue | null,
  kind: ValueKind,
  styles: Record<ValueKind, CellStyle>,
): SheetCell {
  if (value === null) return { value: NONE_LABEL, style: styles.text };
  return { value: kind === 'bps' ? Number(value) / BPS_WHOLE : value, style: styles[kind] };
}

function headerLine(labels: string[]): SheetLine {
  return { cells: labels.map((label) => ({ value: label, style: 'header' })), texts: labels };
}

function rowLine(
  row: ReportRow,
  columns: ReportColumn[],
  styles: Record<ValueKind, CellStyle>,
): SheetLine {
  const values = columns.map((column) => row.values[column.key] ?? null);
  return {
    cells: columns.map((column, index) => valueCell(values[index] ?? null, column.kind, styles)),
    texts: columns.map((column, index) => formatValue(values[index] ?? null, column.kind)),
  };
}

function kpiLine(kpi: ReportKpi): SheetLine {
  return {
    cells: [
      { value: kpi.label, style: 'text' },
      valueCell(kpi.value, kpi.kind, STYLE_OF_KIND),
      { value: kpi.caption, style: 'text' },
    ],
    texts: [kpi.label, formatValue(kpi.value, kpi.kind), kpi.caption],
  };
}

function summaryLines(kpis: ReportKpi[]): SheetLine[] {
  return [unmeasured(SUMMARY_TITLE, 'heading'), headerLine(SUMMARY_HEADERS), ...kpis.map(kpiLine)];
}

function blockLines(block: ReportBlock): SheetLine[] {
  const lines = [unmeasured(block.title, 'heading')];
  if (block.note !== '') lines.push(unmeasured(block.note, 'note'));
  lines.push(headerLine(block.columns.map((column) => column.label)));
  lines.push(...block.rows.map((row) => rowLine(row, block.columns, STYLE_OF_KIND)));
  if (block.total) lines.push(rowLine(block.total, block.columns, TOTAL_STYLE_OF_KIND));
  return [...lines, BLANK];
}

function widthsOf(lines: SheetLine[]): number[] {
  const longest: number[] = [];
  for (const line of lines) {
    line.texts.forEach((text, index) => {
      longest[index] = Math.max(longest[index] ?? 0, text.length);
    });
  }
  return longest.map((length) => Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, length + WIDTH_PADDING)));
}

export function workbookOf(report: ReportSheet): Workbook {
  const lines = [
    unmeasured(report.title, 'title'),
    unmeasured(report.subtitle, 'note'),
    unmeasured(report.lead, 'note'),
    BLANK,
    ...summaryLines(report.kpis),
    BLANK,
    ...report.blocks.flatMap(blockLines),
  ];
  const sheet = {
    name: sheetName(report.name),
    columnWidths: widthsOf(lines),
    frozenRows: 0,
    rows: lines.map((line) => line.cells),
  };
  return { sheets: [sheet] };
}
