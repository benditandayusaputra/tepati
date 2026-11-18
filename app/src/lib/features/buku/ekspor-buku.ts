import { formatLocalDate } from '#lib/domain/dates.ts';
import type { SheetCell, Workbook } from '#lib/domain/xlsx.ts';
import {
  periodNote,
  rupiah,
  sheetOf,
  text,
  totalRupiah,
  totalText,
  type ExportMeta,
} from './ekspor-lembar';
import { CONFIRMATIONS, ENTRY_KINDS } from './labels';
import type { JournalEntry, Statements } from './types';
import type { AccountLedger } from './types-laporan';

const JOURNAL_WIDTHS = [12, 16, 12, 16, 40, 22, 10, 30, 14, 14];
const LEDGER_WIDTHS = [12, 16, 40, 14, 14, 14];
const TRIAL_WIDTHS = [12, 36, 16, 16];
const REVERSED_STATUS = 'Sudah dibalik';

function statusOf(entry: JournalEntry): string {
  if (entry.is_reversed) return REVERSED_STATUS;
  return CONFIRMATIONS[entry.confirmation] ?? entry.confirmation;
}

function journalLines(entry: JournalEntry): SheetCell[][] {
  const head = [
    text(formatLocalDate(entry.date)),
    text(entry.number),
    text(ENTRY_KINDS[entry.kind] ?? entry.kind),
    text(entry.source_number),
    text(entry.description),
    text(statusOf(entry)),
  ];
  return entry.lines.map((line) => [
    ...head,
    text(line.account),
    text(line.account_name),
    rupiah(line.debit),
    rupiah(line.credit),
  ]);
}

export function journalWorkbook(entries: JournalEntry[], meta: ExportMeta): Workbook {
  const head = {
    name: 'Jurnal Umum',
    title: `Jurnal Umum ${meta.businessName}`,
    note: periodNote(meta),
    headers: [
      'Tanggal',
      'Nomor',
      'Jenis',
      'Dokumen',
      'Keterangan',
      'Status',
      'Akun',
      'Nama akun',
      'Debit',
      'Kredit',
    ],
    widths: JOURNAL_WIDTHS,
  };
  return { sheets: [sheetOf(head, entries.flatMap(journalLines))] };
}

export function ledgerWorkbook(
  ledger: AccountLedger,
  accountName: string,
  meta: ExportMeta,
): Workbook {
  const opening = [text(formatLocalDate(meta.period.from)), text(''), text('Saldo awal')];
  const rows = ledger.rows.map((row) => [
    text(formatLocalDate(row.date)),
    text(row.number),
    text(row.description),
    rupiah(row.debit),
    rupiah(row.credit),
    rupiah(row.balance),
  ]);
  const head = {
    name: 'Buku Besar',
    title: `Buku Besar ${accountName}`,
    note: periodNote(meta),
    headers: ['Tanggal', 'Jurnal', 'Keterangan', 'Debit', 'Kredit', 'Saldo'],
    widths: LEDGER_WIDTHS,
  };
  const openingRow = [...opening, rupiah(0), rupiah(0), rupiah(ledger.opening)];
  return { sheets: [sheetOf(head, [openingRow, ...rows])] };
}

export function trialWorkbook(trial: Statements['trial'], meta: ExportMeta): Workbook {
  const rows = trial.rows.map((row) => [
    text(row.code),
    text(row.name),
    rupiah(row.debit),
    rupiah(row.credit),
  ]);
  const total = [
    totalText('Jumlah'),
    totalText(''),
    totalRupiah(trial.total_debit),
    totalRupiah(trial.total_credit),
  ];
  const head = {
    name: 'Neraca Saldo',
    title: `Neraca Saldo ${meta.businessName}`,
    note: periodNote(meta),
    headers: ['Akun', 'Nama akun', 'Debit', 'Kredit'],
    widths: TRIAL_WIDTHS,
  };
  return { sheets: [sheetOf(head, [...rows, total])] };
}
