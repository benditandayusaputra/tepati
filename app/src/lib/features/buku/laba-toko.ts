import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import { MARGIN_LABEL, PROFIT_LABEL, PROFIT_ROWS } from './labels-laporan';
import { permilLabel } from './period';
import type { PartnerProfit, PartnerReport, ProfitComponents } from './types';

export type ProfitRowKind = 'pos' | 'laba' | 'margin';

export interface ProfitRow {
  label: string;
  amounts: number[];
  kind: ProfitRowKind;
}

export interface SheetRow {
  label: string;
  values: string[];
  kind: ProfitRowKind;
}

type Component = Exclude<keyof ProfitComponents, 'profit' | 'margin_permil'>;

const SIGNED_COMPONENTS: [Component, number][] = [
  ['sales', 1],
  ['commission', -1],
  ['cogs', -1],
  ['unsold', -1],
  ['shrinkage', -1],
  ['compensation', 1],
  ['delivery', -1],
];

const CAUSES: [Component, string][] = [
  ['unsold', 'barang tak laku'],
  ['shrinkage', 'selisih kiriman'],
  ['delivery', 'bensin antar'],
];
const CAUSES_SHOWN = 2;
const LIST_FORMAT = new Intl.ListFormat('id-ID', { style: 'long', type: 'conjunction' });

export function lowestPartnerID(report: PartnerReport): string | null {
  if (report.partners.length < 2) return null;
  const lowest = report.partners.reduce((low, partner) =>
    partner.margin_permil < low.margin_permil ? partner : low,
  );
  return lowest.partnership_id;
}

function focusPartner(report: PartnerReport): PartnerProfit | undefined {
  const lowestID = lowestPartnerID(report);
  return (
    report.partners.find((partner) => partner.partnership_id === lowestID) ?? report.partners[0]
  );
}

export function profitSentence(report: PartnerReport): string {
  const focus = focusPartner(report);
  if (!focus) return '';
  const others = report.partners
    .filter((partner) => partner !== focus)
    .map((partner) => partner.margin_permil)
    .toSorted((a, b) => a - b);
  if (focus.profit < 0) {
    return `Di ${focus.name} kamu rugi ${formatRupiah(-focus.profit)} pada periode ini.${othersText(others)}`;
  }
  const only = others.length > 0 ? 'cuma untung' : 'untung';
  return `Di ${focus.name} kamu ${only} ${permilLabel(focus.margin_permil)} pada periode ini.${othersText(others)}`;
}

function othersText(margins: number[]): string {
  if (margins.length === 0) return '';
  return ` ${margins.length} toko lain memberi ${LIST_FORMAT.format(margins.map(permilLabel))}.`;
}

export function causeSentence(partner: PartnerProfit | undefined): string {
  if (!partner) return '';
  const largest = CAUSES.filter(([key]) => partner[key] > 0)
    .toSorted(([a], [b]) => partner[b] - partner[a])
    .slice(0, CAUSES_SHOWN)
    .map(([key, label]) => `${label} ${formatRupiah(partner[key])}`);
  if (largest.length === 0) return '';
  return `Penyebab terbesarnya ${LIST_FORMAT.format(largest)}.`;
}

export function focusCause(report: PartnerReport): string {
  return causeSentence(focusPartner(report));
}

export function profitMatrix(report: PartnerReport): ProfitRow[] {
  const columns: ProfitComponents[] = [...report.partners, report.total];
  const components = SIGNED_COMPONENTS.map(([key, sign], index) => ({
    label: PROFIT_ROWS[index] ?? key,
    amounts: columns.map((column) => sign * column[key]),
    kind: 'pos' as const,
  }));
  return [
    ...components,
    { label: PROFIT_LABEL, amounts: columns.map((column) => column.profit), kind: 'laba' },
    { label: MARGIN_LABEL, amounts: columns.map((column) => column.margin_permil), kind: 'margin' },
  ];
}

function amountText(amount: number): string {
  return amount < 0 ? `(${formatThousands(-amount)})` : formatThousands(amount);
}

export function sheetRows(report: PartnerReport): SheetRow[] {
  return profitMatrix(report).map((row) => ({
    label: row.label,
    kind: row.kind,
    values: row.amounts.map((amount) =>
      row.kind === 'margin' ? permilLabel(amount) : amountText(amount),
    ),
  }));
}
