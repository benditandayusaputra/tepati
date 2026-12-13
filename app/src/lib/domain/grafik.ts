import type { TableColumn, TableRow } from './tabel';

export type ChartTone = 'karbon' | 'magenta' | 'kuning' | 'hijau' | 'lembut';

export interface ChartPoint {
  key: string;
  label: string;
  tick: string;
  value: number;
  valueLabel: string;
  detail?: string;
  href?: string;
}

export interface DonutSlice {
  key: string;
  label: string;
  value: number;
  valueLabel: string;
  tone: ChartTone;
}

export interface AxisTick {
  value: number;
  percent: number;
}

export interface Axis {
  floor: number;
  ceiling: number;
  ticks: AxisTick[];
}

export interface Column {
  key: string;
  left: number;
  width: number;
  top: number;
  height: number;
}

export interface Arc {
  key: string;
  length: number;
  offset: number;
}

export interface TableHeaders {
  label: string;
  value: string;
  share?: string;
}

interface ChartTable {
  columns: TableColumn[];
  rows: TableRow[];
}

const TARGET_TICKS = 4;
const NICE_FACTORS = [1, 2, 5, 10];
const DECIMAL_BASE = 10;
const WHOLE_PERCENT = 100;
const COLUMN_SHARE = 0.64;
const HALF = 0.5;
const TENTHS = 10;
const TOOLTIP_EDGE = 0.2;
const DEFAULT_SHARE_HEADER = 'Bagian';

export function axisOf(values: number[]): Axis {
  const peak = Math.max(0, ...values);
  const low = Math.min(0, ...values);
  const step = niceStep((peak - low) / TARGET_TICKS);
  const floor = Math.floor(low / step) * step;
  const ceiling = Math.max(floor + step, Math.ceil(peak / step) * step);
  const ticks = Array.from({ length: (ceiling - floor) / step + 1 }, (_, index) => {
    const value = floor + index * step;
    return { value, percent: round1(((value - floor) / (ceiling - floor)) * WHOLE_PERCENT) };
  });
  return { floor, ceiling, ticks };
}

export function columnsOf(points: ChartPoint[], axis: Axis): Column[] {
  const slot = WHOLE_PERCENT / Math.max(1, points.length);
  const width = round1(slot * COLUMN_SHARE);
  const span = axis.ceiling - axis.floor;
  const zeroLine = (axis.ceiling / span) * WHOLE_PERCENT;
  return points.map((point, index) => {
    const height = round1((Math.abs(point.value) / span) * WHOLE_PERCENT);
    return {
      key: point.key,
      left: round1(index * slot + (slot - width) * HALF),
      width,
      top: round1(point.value < 0 ? zeroLine : zeroLine - height),
      height,
    };
  });
}

export type TooltipAnchor = 'start' | 'center' | 'end';

export function pointIndexAt(ratio: number, count: number): number {
  return Math.min(Math.max(Math.floor(ratio * count), 0), count - 1);
}

export function tooltipAnchorOf(index: number, count: number): TooltipAnchor {
  const centre = (index + HALF) / count;
  if (centre < TOOLTIP_EDGE) return 'start';
  if (centre > 1 - TOOLTIP_EDGE) return 'end';
  return 'center';
}

export function arcsOf(slices: DonutSlice[], circumference: number, gap: number): Arc[] {
  const total = sumOf(slices.map((slice) => slice.value));
  const hasGaps = slices.filter((slice) => slice.value > 0).length > 1;
  let start = 0;
  return slices.map((slice) => {
    const raw = total === 0 ? 0 : round1((slice.value / total) * circumference);
    const offset = start === 0 ? 0 : -round1(start);
    start += raw;
    return { key: slice.key, length: hasGaps ? Math.max(0, round1(raw - gap)) : raw, offset };
  });
}

export function percentOf(part: number, whole: number): number {
  if (whole <= 0) return 0;
  return Math.min(WHOLE_PERCENT, Math.max(0, round1((part / whole) * WHOLE_PERCENT)));
}

export function sharePercents(values: number[]): number[] {
  const total = sumOf(values);
  if (total === 0) return values.map(() => 0);
  let running = 0;
  let previous = 0;
  return values.map((value) => {
    running += value;
    const next = Math.round((running / total) * WHOLE_PERCENT);
    const part = next - previous;
    previous = next;
    return part;
  });
}

export function chartTable(points: ChartPoint[], headers: TableHeaders): ChartTable {
  return {
    columns: baseColumns(headers),
    rows: points.map((point, index) => ({
      key: point.key,
      cells: { label: point.label, value: point.valueLabel },
      sortValues: { label: index, value: point.value },
    })),
  };
}

export function shareTable(slices: DonutSlice[], headers: TableHeaders): ChartTable {
  const percents = sharePercents(slices.map((slice) => slice.value));
  const shareColumn = {
    key: 'share',
    label: headers.share ?? DEFAULT_SHARE_HEADER,
    isNumeric: true,
  };
  return {
    columns: [...baseColumns(headers), shareColumn],
    rows: slices.map((slice, index) => ({
      key: slice.key,
      cells: { label: slice.label, value: slice.valueLabel, share: `${percents[index]}%` },
      sortValues: { value: slice.value, share: slice.value },
    })),
  };
}

export function columnSummary(title: string, points: ChartPoint[], totalLabel: string): string {
  if (points.every((point) => point.value === 0))
    return `${title}. Belum ada data pada rentang ini.`;
  const highest = points.reduce((best, point) => (point.value > best.value ? point : best));
  return `${title}. Total ${totalLabel}. Tertinggi ${highest.valueLabel} pada ${highest.label}.`;
}

export function shareSummary(title: string, slices: DonutSlice[]): string {
  const percents = sharePercents(slices.map((slice) => slice.value));
  const parts = slices.map(
    (slice, index) => `${slice.label} ${slice.valueLabel}, ${percents[index]}%`,
  );
  return `${title}. ${parts.join('; ')}.`;
}

function niceStep(raw: number): number {
  if (raw <= 1) return 1;
  let magnitude = 1;
  while (magnitude * DECIMAL_BASE <= raw) magnitude *= DECIMAL_BASE;
  const factor = NICE_FACTORS.find((candidate) => candidate * magnitude >= raw) ?? DECIMAL_BASE;
  return factor * magnitude;
}

function baseColumns(headers: TableHeaders): TableColumn[] {
  return [
    { key: 'label', label: headers.label },
    { key: 'value', label: headers.value, isNumeric: true },
  ];
}

export function sumOf(values: number[]): number {
  return values.reduce((total, value) => total + value, 0);
}

function round1(value: number): number {
  return Math.round(value * TENTHS) / TENTHS;
}
