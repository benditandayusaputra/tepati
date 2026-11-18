import type {
  BlockSpan,
  ReportBlock,
  ReportColumn,
  ReportKpi,
  ReportRow,
  ValueKind,
} from '#lib/domain/laporan.ts';
import { rangeLabel } from '#lib/domain/laporan.ts';
import { zoneLabel } from '#lib/domain/zones.ts';
import { LABELS } from './labels';
import type { Period } from './types';

export interface BlockInput {
  key: string;
  title: string;
  columns: ReportColumn[];
  rows: ReportRow[];
  total?: ReportRow;
  note?: string;
  span?: BlockSpan;
}

export function block(input: BlockInput): ReportBlock {
  return {
    key: input.key,
    title: input.title,
    note: input.note ?? '',
    columns: input.columns,
    rows: input.rows,
    total: input.total ?? null,
    emptyMessage: LABELS.blockEmpty,
    span: input.span ?? 'full',
  };
}

export function column(key: string, label: string, kind: ValueKind): ReportColumn {
  return { key, label, kind };
}

export function kpi(label: string, value: number | null, kind: ValueKind): ReportKpi {
  return { key: label, label, value, kind, caption: '', tone: 'umum' };
}

export function totalRow(values: ReportRow['values']): ReportRow {
  return { key: 'total', values: { name: LABELS.total, ...values } };
}

export function subtitleOf(name: string, report: { period: Period; timezone: string }): string {
  return `${name}, ${rangeLabel(report.period)} (${zoneLabel(report.timezone)})`;
}

export function reportFileName(tab: string, period: Period): string {
  return `laporan-${tab}-${period.from}-${period.to}.xlsx`;
}
