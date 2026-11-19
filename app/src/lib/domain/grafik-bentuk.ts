import type { TableColumn, TableRow } from './tabel';
import {
  sumOf,
  type Axis,
  type ChartPoint,
  type ChartTone,
  type DonutSlice,
  type TableHeaders,
} from './grafik';

export interface LinePoint {
  key: string;
  x: number;
  y: number;
}

export interface LineShape {
  line: string;
  area: string;
  dots: LinePoint[];
}

export interface StackBar {
  key: string;
  label: string;
  valueLabel: string;
  slices: DonutSlice[];
}

export interface StackSegment {
  key: string;
  tone: ChartTone;
  width: number;
}

const WHOLE_PERCENT = 100;
const HALF = 0.5;
const TENTHS = 10;

export function lineShapeOf(points: ChartPoint[], axis: Axis): LineShape {
  const slot = WHOLE_PERCENT / Math.max(1, points.length);
  const span = axis.ceiling - axis.floor;
  const zeroY = round1((axis.ceiling / span) * WHOLE_PERCENT);
  const dots = points.map((point, index) => ({
    key: point.key,
    x: round1((index + HALF) * slot),
    y: round1(((axis.ceiling - point.value) / span) * WHOLE_PERCENT),
  }));
  const path = dots.map((dot) => `${dot.x},${dot.y}`).join(' L');
  const first = dots[0]?.x ?? 0;
  const last = dots.at(-1)?.x ?? 0;
  return {
    line: dots.length === 0 ? '' : `M${path}`,
    area: dots.length === 0 ? '' : `M${first},${zeroY} L${path} L${last},${zeroY} Z`,
    dots,
  };
}

export function stackSegmentsOf(bars: StackBar[]): StackSegment[][] {
  const totals = bars.map((bar) => sumOf(bar.slices.map((slice) => positive(slice.value))));
  const widest = Math.max(0, ...totals);
  return bars.map((bar) =>
    bar.slices.map((slice) => ({
      key: slice.key,
      tone: slice.tone,
      width: widest === 0 ? 0 : round1((positive(slice.value) / widest) * WHOLE_PERCENT),
    })),
  );
}

export function stackTable(
  bars: StackBar[],
  headers: TableHeaders,
): { columns: TableColumn[]; rows: TableRow[] } {
  const columns: TableColumn[] = [
    { key: 'label', label: headers.label },
    { key: 'value', label: headers.value, isNumeric: true },
  ];
  const rows = bars.flatMap((bar) => [
    { key: bar.key, cells: { label: bar.label, value: bar.valueLabel } },
    ...bar.slices.map((slice) => ({
      key: `${bar.key}-${slice.key}`,
      cells: { label: `${bar.label}: ${slice.label}`, value: slice.valueLabel },
    })),
  ]);
  return { columns, rows };
}

export function stackSummary(title: string, bars: StackBar[]): string {
  const parts = bars.map((bar) => {
    const slices = bar.slices.map((slice) => `${slice.label} ${slice.valueLabel}`).join(', ');
    return `${bar.label} ${bar.valueLabel}: ${slices}`;
  });
  return `${title}. ${parts.join('; ')}.`;
}

function positive(value: number): number {
  return Math.max(0, value);
}

function round1(value: number): number {
  return Math.round(value * TENTHS) / TENTHS;
}
