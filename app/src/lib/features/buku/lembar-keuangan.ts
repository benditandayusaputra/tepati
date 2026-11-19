import { formatLocalDate } from '#lib/domain/dates.ts';
import { periodLabel } from '#lib/features/dasbor/series.ts';
import { STATEMENT_LABELS as L } from './labels-keuangan';
import { ACTIVITY_LABELS, ACTIVITY_TOTALS } from './labels-laporan';
import type { PeriodRange } from './period';
import type { ReportRow, Statements } from './types';
import type { CashActivity, CashFlow } from './types-laporan';

export type LineKind = 'bagian' | 'pos' | 'subjumlah' | 'jumlah';

export interface StatementLine {
  kind: LineKind;
  label: string;
  amount: number | null;
  previous: number | null;
}

type Income = Statements['income'];
type Position = Statements['position'];

interface Builder<T> {
  heading: (label: string) => StatementLine;
  items: (select: (report: T) => ReportRow[]) => StatementLine[];
  line: (kind: LineKind, label: string, select: (report: T) => number) => StatementLine;
}

function builderOf<T>(current: T, previous: T | null): Builder<T> {
  return {
    heading: (label) => ({ kind: 'bagian', label, amount: null, previous: null }),
    items: (select) => itemLines(select(current), previous === null ? null : select(previous)),
    line: (kind, label, select) => ({
      kind,
      label,
      amount: select(current),
      previous: previous === null ? null : select(previous),
    }),
  };
}

function rowKey(row: ReportRow): string {
  return `${row.code}|${row.name}`;
}

function amountIn(rows: ReportRow[], key: string): number {
  return rows.find((row) => rowKey(row) === key)?.amount ?? 0;
}

function itemLines(current: ReportRow[], previous: ReportRow[] | null): StatementLine[] {
  const currentKeys = new Set(current.map(rowKey));
  const onlyPrevious = (previous ?? []).filter((row) => !currentKeys.has(rowKey(row)));
  return [...current, ...onlyPrevious].map((row) => ({
    kind: 'pos',
    label: row.name,
    amount: amountIn(current, rowKey(row)),
    previous: previous === null ? null : amountIn(previous, rowKey(row)),
  }));
}

function otherLines(
  build: Builder<Income>,
  current: Income,
  previous: Income | null,
): StatementLine[] {
  const hasOther = current.other.length > 0 || (previous?.other.length ?? 0) > 0;
  if (!hasOther) return [];
  return [
    build.heading(L.other),
    ...build.items((report) => report.other),
    build.line('subjumlah', L.totalOther, (report) => report.total_other),
  ];
}

export function incomeLines(current: Income, previous: Income | null): StatementLine[] {
  const build = builderOf(current, previous);
  return [
    build.heading(L.revenue),
    ...build.items((report) => report.revenue),
    build.line('subjumlah', L.totalRevenue, (report) => report.total_revenue),
    build.line('pos', L.cogs, (report) => report.cogs),
    build.line('subjumlah', L.grossProfit, (report) => report.gross_profit),
    build.heading(L.expenses),
    ...build.items((report) => report.expenses),
    build.line('subjumlah', L.totalExpenses, (report) => report.total_expenses),
    build.line('subjumlah', L.operatingProfit, (report) => report.operating_profit),
    ...otherLines(build, current, previous),
    build.line('subjumlah', L.profitBeforeTax, (report) => report.profit_before_tax),
    build.line('pos', L.tax, (report) => report.tax),
    build.line('jumlah', L.netProfit, (report) => report.net_profit),
  ];
}

export function positionLines(current: Position, previous: Position | null): StatementLine[] {
  const build = builderOf(current, previous);
  return [
    build.heading(L.currentAssets),
    ...build.items((report) => report.current_assets),
    build.line('subjumlah', L.totalCurrentAssets, (report) => report.total_current_assets),
    build.heading(L.fixedAssets),
    ...build.items((report) => report.fixed_assets),
    build.line('subjumlah', L.totalFixedAssets, (report) => report.total_fixed_assets),
    build.line('jumlah', L.totalAssets, (report) => report.total_assets),
    build.heading(L.liabilities),
    ...build.items((report) => report.liabilities),
    build.line('subjumlah', L.totalLiabilities, (report) => report.total_liabilities),
    build.heading(L.equity),
    ...build.items((report) => report.equity),
    build.line('subjumlah', L.totalEquity, (report) => report.total_equity),
    build.line('jumlah', L.totalLiabilitiesEquity, (report) => report.total_liabilities_equity),
  ];
}

export function cashFlowLines(current: CashFlow, previous: CashFlow | null): StatementLine[] {
  const build = builderOf(current, previous);
  const activities = current.activities.flatMap((activity) => {
    const select = (flow: CashFlow) => activityOf(flow, activity.kind);
    return [
      build.heading(ACTIVITY_LABELS[activity.kind]),
      ...build.items((flow) => cashRows(select(flow))),
      build.line('subjumlah', ACTIVITY_TOTALS[activity.kind], (flow) => select(flow)?.total ?? 0),
    ];
  });
  return [
    ...activities,
    build.line('subjumlah', L.netChange, (flow) => flow.net_change),
    build.line('pos', L.beginning, (flow) => flow.beginning),
    build.line('jumlah', L.ending, (flow) => flow.ending),
  ];
}

function activityOf(flow: CashFlow, kind: CashActivity['kind']): CashActivity | undefined {
  return flow.activities.find((activity) => activity.kind === kind);
}

function cashRows(activity: CashActivity | undefined): ReportRow[] {
  return (activity?.items ?? []).map((item) => ({
    code: '',
    name: item.label,
    amount: item.amount,
  }));
}

export function periodCaption(period: PeriodRange, previous: PeriodRange | null): string {
  const current = periodLabel(period);
  return previous ? `${current}, dibanding ${periodLabel(previous)}` : current;
}

export function asOfCaption(period: PeriodRange, previous: PeriodRange | null): string {
  const current = `Per ${formatLocalDate(period.to)}`;
  return previous ? `${current}, dibanding per ${formatLocalDate(previous.to)}` : current;
}
