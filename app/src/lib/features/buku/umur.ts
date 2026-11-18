import { formatLocalDate } from '#lib/domain/dates.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import { NO_PARTY_NAME, PARTY_LABELS } from './labels-laporan';
import type { Aging, AgingAccount, AgingParty } from './types-laporan';

const BUCKET_KEYS = ['b0', 'b1', 'b2', 'b3'];
const SECOND_THRESHOLD = 1;

export function bucketLabels(days: number[]): string[] {
  const starts = [0, ...days.map((day) => day + 1)];
  const ranges = days.map((day, index) => `${starts[index]} sampai ${day} hari`);
  return [...ranges, `Lebih dari ${days.at(-1) ?? 0} hari`];
}

export function agingSentence(aging: Aging): string {
  const { receivables, receivables_over_second: overSecond } = aging.totals;
  if (receivables === 0) return `Tidak ada piutang terbuka per ${formatLocalDate(aging.as_of)}.`;
  const sentence = `Piutang ${formatRupiah(receivables)}.`;
  if (overSecond === 0) return sentence;
  const threshold = aging.bucket_days[SECOND_THRESHOLD] ?? 0;
  return `${sentence} ${formatRupiah(overSecond)} di antaranya lebih dari ${threshold} hari.`;
}

export function partyLabelOf(account: AgingAccount): string {
  return PARTY_LABELS[account.parties[0]?.kind ?? 'NONE'];
}

export function partyName(party: AgingParty): string {
  return party.kind === 'NONE' ? NO_PARTY_NAME : party.name;
}

export function agingColumns(labels: string[], partyLabel: string): TableColumn[] {
  return [
    { key: 'pihak', label: partyLabel },
    ...BUCKET_KEYS.map((key, index) => ({ key, label: labels[index] ?? '', isNumeric: true })),
    { key: 'jumlah', label: 'Jumlah', isNumeric: true },
  ];
}

export function agingRows(account: AgingAccount): TableRow[] {
  return account.parties.map((party) => {
    const cells: Record<string, string> = { pihak: partyName(party) };
    const sortValues: Record<string, number> = { jumlah: party.total };
    BUCKET_KEYS.forEach((key, index) => {
      const amount = party.buckets[index] ?? 0;
      cells[key] = formatRupiah(amount);
      sortValues[key] = amount;
    });
    cells.jumlah = formatRupiah(party.total);
    return { key: `${account.code}-${party.key}`, cells, sortValues };
  });
}

export const NOTES_PARTY_COLUMNS: TableColumn[] = [
  { key: 'pihak', label: 'Pihak' },
  { key: 'jumlah', label: 'Jumlah', isNumeric: true },
  { key: 'umur', label: 'Umur tertua' },
];

export function oldestBucketLabel(party: AgingParty, labels: string[]): string {
  const index = party.buckets.findLastIndex((amount) => amount > 0);
  return index < 0 ? '' : (labels[index] ?? '');
}

export function notesPartyRows(accounts: AgingAccount[], labels: string[]): TableRow[] {
  return accounts.flatMap((account) =>
    account.parties.map((party) => ({
      key: `${account.code}-${party.key}`,
      cells: {
        pihak: `${partyName(party)}, ${account.name}`,
        jumlah: formatRupiah(party.total),
        umur: oldestBucketLabel(party, labels),
      },
      sortValues: { jumlah: party.total },
    })),
  );
}
