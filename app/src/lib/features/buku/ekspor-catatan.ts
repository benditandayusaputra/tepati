import { formatLocalDate } from '#lib/domain/dates.ts';
import type { SheetCell } from '#lib/domain/xlsx.ts';
import { formatThousands } from '#lib/domain/rupiah.ts';
import { percent, rupiah, text } from './ekspor-lembar';
import { FIXED_ASSET_LABELS, NOTES_DETAILS } from './labels-laporan';
import { partyName } from './umur';
import type { AgingAccount, Notes } from './types-laporan';

function textRow(butir: string, uraian: string): SheetCell[] {
  return [text(butir), text(uraian)];
}

function amountRow(butir: string, uraian: string, amount: number): SheetCell[] {
  return [text(butir), text(uraian), rupiah(amount)];
}

function generalText(general: Notes['general']): string {
  const started = formatLocalDate(general.started_on);
  return `${general.name}, ${general.form_label}, ${general.address}, ${general.activity}. Pembukuan di Tepati sejak ${started}.`;
}

function partyRows(butir: string, label: string, accounts: AgingAccount[]): SheetCell[][] {
  return accounts.flatMap((account) =>
    account.parties.map((party) =>
      amountRow(butir, `${label}: ${account.name}, ${partyName(party)}`, party.total),
    ),
  );
}

function fixedAssetRows(assets: Notes['fixed_assets']): SheetCell[][] {
  const label = NOTES_DETAILS.fixedAssets;
  return [
    ...assets.rows.map((row) =>
      amountRow(
        '5d',
        `${label}: ${row.name} ${FIXED_ASSET_LABELS.closing.toLowerCase()}`,
        row.closing,
      ),
    ),
    amountRow(
      '5d',
      `${label}: ${FIXED_ASSET_LABELS.accumulated.toLowerCase()}`,
      assets.accumulated.closing,
    ),
    amountRow('5d', `${label}: ${FIXED_ASSET_LABELS.bookValue.toLowerCase()}`, assets.book_value),
  ];
}

function detailRows(notes: Notes): SheetCell[][] {
  return [
    ...notes.cash.map((row) => amountRow('5a', `${NOTES_DETAILS.cash}: ${row.name}`, row.amount)),
    ...partyRows('5b', NOTES_DETAILS.receivables, notes.receivables),
    ...notes.inventory.map((row) =>
      amountRow(
        '5c',
        `${NOTES_DETAILS.inventory}: ${[row.name, row.location].filter(Boolean).join(', ')}`,
        row.amount,
      ),
    ),
    ...fixedAssetRows(notes.fixed_assets),
    ...partyRows('5e', NOTES_DETAILS.payables, notes.payables),
    ...notes.deposits.map((row) =>
      amountRow(
        '5f',
        `${NOTES_DETAILS.deposits}: ${[row.code, row.title].filter(Boolean).join(' ')}`,
        row.amount,
      ),
    ),
  ];
}

function consignedRows(notes: Notes): SheetCell[][] {
  return notes.consigned.map((row) =>
    amountRow(
      '6',
      `${row.consignor_name}, ${formatThousands(row.units)} unit, nilai jual`,
      row.retail_value,
    ),
  );
}

export function notesRows(notes: Notes): SheetCell[][] {
  return [
    textRow('1', generalText(notes.general)),
    textRow('2', notes.statement),
    textRow('3', notes.basis),
    ...notes.policies.map((policy) => textRow('4', policy)),
    ...detailRows(notes),
    ...consignedRows(notes),
    [text('7'), text('Rasio terkonfirmasi'), percent(notes.confirmed_ratio_permil)],
  ];
}
