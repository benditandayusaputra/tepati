import type { StackBar } from '#lib/domain/grafik-bentuk.ts';
import type { ChartPoint, DonutSlice } from '#lib/domain/grafik.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { STATEMENT_LABELS as L } from './labels-keuangan';
import type { ReportRow, Statements } from './types';

export const EXPENSE_BARS_LIMIT = 5;

function point(key: string, label: string, value: number): ChartPoint {
  return { key, label, tick: label, value, valueLabel: formatRupiah(value) };
}

function slice(spec: Omit<DonutSlice, 'valueLabel'>): DonutSlice {
  return { ...spec, valueLabel: formatRupiah(spec.value) };
}

export function incomePoints(income: Statements['income']): ChartPoint[] {
  return [
    point('pendapatan', L.revenue, income.total_revenue),
    point('hpp', L.cogs, income.cogs),
    point('beban', L.expenses, income.total_expenses),
    point('laba', L.netProfit, income.net_profit),
  ];
}

export function positionBars(position: Statements['position']): StackBar[] {
  return [
    {
      key: 'aset',
      label: L.totalAssets,
      valueLabel: formatRupiah(position.total_assets),
      slices: [
        slice({
          key: 'lancar',
          label: L.currentAssets,
          value: position.total_current_assets,
          tone: 'karbon',
        }),
        slice({
          key: 'tetap',
          label: L.fixedAssets,
          value: position.total_fixed_assets,
          tone: 'hijau',
        }),
      ],
    },
    {
      key: 'sumber',
      label: L.liabilitiesEquity,
      valueLabel: formatRupiah(position.total_liabilities_equity),
      slices: [
        slice({
          key: 'liabilitas',
          label: L.liabilities,
          value: position.total_liabilities,
          tone: 'kuning',
        }),
        slice({ key: 'ekuitas', label: L.equity, value: position.total_equity, tone: 'magenta' }),
      ],
    },
  ];
}

export function expensePoints(expenses: ReportRow[]): ChartPoint[] {
  return expenses
    .filter((row) => row.amount > 0)
    .toSorted((a, b) => b.amount - a.amount)
    .slice(0, EXPENSE_BARS_LIMIT)
    .map((row) => point(`${row.code}|${row.name}`, row.name, row.amount));
}
