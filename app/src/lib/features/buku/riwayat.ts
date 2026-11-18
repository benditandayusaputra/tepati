import { formatLocalDate, formatLocalMonth } from '#lib/domain/dates.ts';
import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import { accountLabel } from './akun';
import { MOVEMENT_KINDS, SCHEDULE_STATUS } from './labels-laporan';
import type { PeriodRange } from './period';
import type { Statements } from './types';
import type { MovementRow, ScheduleRow } from './types-laporan';

export const LEDGER_PAGE_SIZE = 20;
export const TRIAL_PAGE_SIZE = 50;
export const AGING_PAGE_SIZE = 10;
export const NOTES_PARTY_PAGE_SIZE = 10;
export const MONTHS_PAGE_SIZE = 12;
export const MOVEMENTS_PAGE_SIZE = 20;

export const SCHEDULE_COLUMNS: TableColumn[] = [
  { key: 'bulan', label: 'Bulan' },
  { key: 'beban', label: 'Beban', isNumeric: true },
  { key: 'akumulasi', label: 'Akumulasi', isNumeric: true },
  { key: 'nilai', label: 'Nilai buku', isNumeric: true },
  { key: 'status', label: 'Status' },
];

export const MOVEMENT_COLUMNS: TableColumn[] = [
  { key: 'tanggal', label: 'Tanggal' },
  { key: 'jenis', label: 'Jenis' },
  { key: 'jumlah', label: 'Jumlah', isNumeric: true },
  { key: 'nilai', label: 'Nilai', isNumeric: true },
  { key: 'sisa', label: 'Sisa', isNumeric: true },
  { key: 'nilai_sisa', label: 'Nilai sisa', isNumeric: true },
];

export const TRIAL_COLUMNS: TableColumn[] = [
  { key: 'akun', label: 'Akun' },
  { key: 'debit', label: 'Debit', isNumeric: true },
  { key: 'kredit', label: 'Kredit', isNumeric: true },
];

export function scheduleRows(rows: ScheduleRow[]): TableRow[] {
  return rows.map((row) => ({
    key: row.month,
    cells: {
      bulan: formatLocalMonth(row.month),
      beban: formatRupiah(row.charge),
      akumulasi: formatRupiah(row.accumulated),
      nilai: formatRupiah(row.book_value),
      status: SCHEDULE_STATUS[row.status],
    },
    sortValues: {
      bulan: row.month,
      beban: row.charge,
      akumulasi: row.accumulated,
      nilai: row.book_value,
    },
  }));
}

export function movementRows(rows: MovementRow[], unit: string): TableRow[] {
  const quantity = (qty: number) => `${formatThousands(qty)} ${unit}`;
  return rows.map((row, index) => ({
    key: row.id,
    cells: {
      tanggal: formatLocalDate(row.date),
      jenis: MOVEMENT_KINDS[row.kind],
      jumlah: quantity(row.qty),
      nilai: formatRupiah(row.value),
      sisa: quantity(row.balance_qty),
      nilai_sisa: formatRupiah(row.balance_value),
    },
    sortValues: {
      tanggal: index,
      jumlah: row.qty,
      nilai: row.value,
      sisa: row.balance_qty,
      nilai_sisa: row.balance_value,
    },
  }));
}

export function ledgerHref(code: string, period: PeriodRange): string {
  const query = new URLSearchParams({ akun: code, dari: period.from, sampai: period.to });
  return `/app/buku/buku-besar?${query.toString()}`;
}

export function trialRows(trial: Statements['trial'], period: PeriodRange): TableRow[] {
  return trial.rows.map((row) => ({
    key: row.code,
    href: ledgerHref(row.code, period),
    cells: {
      akun: accountLabel(row),
      debit: row.debit ? formatRupiah(row.debit) : '',
      kredit: row.credit ? formatRupiah(row.credit) : '',
    },
    sortValues: { akun: row.code, debit: row.debit, kredit: row.credit },
  }));
}
