import { formatLocalMonth } from '#lib/domain/dates.ts';
import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import { CHECK_LABELS, type CheckChip } from './labels-laporan';
import type { ClosedPeriod, ClosingCheck } from './types-laporan';

export const PERIOD_COLUMNS: TableColumn[] = [
  { key: 'bulan', label: 'Bulan' },
  { key: 'ditutup', label: 'Ditutup' },
  { key: 'status', label: 'Status' },
];

const NAME_SEPARATOR = ', ';

export function checkLabel(check: ClosingCheck): string {
  const labels = CHECK_LABELS[check.code];
  if (check.is_passed) return labels.passed;
  return labels.failed
    .replace('{names}', check.names.join(NAME_SEPARATOR))
    .replace('{n}', String(check.count));
}

export function checkChip(check: ClosingCheck): CheckChip {
  if (check.is_passed) return 'beres';
  return check.is_blocking ? 'belum' : 'perhatian';
}

function statusOf(period: ClosedPeriod, timezone: string): string {
  if (!period.reopened_at) return 'Tertutup';
  const reopened = formatDateTimeInZone(period.reopened_at, timezone);
  return `Dibuka kembali ${reopened}: ${period.reopen_reason}`;
}

export function periodRows(periods: ClosedPeriod[], timezone: string): TableRow[] {
  return periods.map((period) => ({
    key: period.month,
    cells: {
      bulan: formatLocalMonth(period.month),
      ditutup: formatDateTimeInZone(period.closed_at, timezone),
      status: statusOf(period, timezone),
    },
    sortValues: { bulan: period.month },
  }));
}
