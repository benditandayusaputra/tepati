import type { CellTone, TableRow } from '#lib/domain/tabel.ts';

export const CELL_TONE_CLASS: Record<CellTone, string> = {
  aman: 'font-semibold text-cap-hijau',
  peringatan: 'font-semibold text-cap-kuning',
  bahaya: 'font-semibold text-cap-merah',
};

export function toneClassOf(row: TableRow, key: string): string {
  const tone = row.tones?.[key];
  return tone ? CELL_TONE_CLASS[tone] : '';
}

export function toneOn(key: string, tone: CellTone | undefined): TableRow['tones'] {
  return tone ? { [key]: tone } : undefined;
}
