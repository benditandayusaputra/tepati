import { formatLocalDate } from '#lib/domain/dates.ts';
import type { Sheet, SheetCell, Workbook } from '#lib/domain/xlsx.ts';
import {
  cell,
  heading,
  percent,
  periodNote,
  reportRows,
  rupiah,
  sheetOf,
  text,
  type ExportMeta,
} from './ekspor-lembar';
import { notesRows } from './ekspor-catatan';
import { ACTIVITY_LABELS, ACTIVITY_TOTALS } from './labels-laporan';
import { profitMatrix, type ProfitRow } from './laba-toko';
import { agingSentence, bucketLabels, partyName } from './umur';
import type { PartnerReport, Statements } from './types';
import type { Aging, AgingAccount, CashFlow, Notes } from './types-laporan';

const STATEMENT_WIDTHS = [44, 18];
const AGING_WIDTHS = [30, 30, 16, 16, 16, 16, 16];
const PARTNER_NAME_WIDTH = 26;
const PARTNER_VALUE_WIDTH = 16;

export interface StatementsExport {
  statements: Statements;
  cashFlow: CashFlow;
  notes: Notes;
}

function statementSheet(name: string, meta: ExportMeta, rows: SheetCell[][]): Sheet {
  const title = `${name} ${meta.businessName}`;
  const head = {
    name,
    title,
    note: periodNote(meta),
    headers: ['Pos', 'Jumlah'],
    widths: STATEMENT_WIDTHS,
  };
  return sheetOf(head, rows);
}

function incomeRows(income: Statements['income']): SheetCell[][] {
  return [
    ...reportRows(income.revenue, {
      label: 'Jumlah pendapatan usaha',
      amount: income.total_revenue,
    }),
    ...reportRows([{ code: '5101', name: 'Harga pokok penjualan', amount: income.cogs }], {
      label: 'Laba kotor',
      amount: income.gross_profit,
    }),
    ...reportRows(income.expenses, { label: 'Laba usaha', amount: income.operating_profit }),
    ...reportRows(income.other, { label: 'Laba sebelum pajak', amount: income.profit_before_tax }),
    ...reportRows([{ code: '8101', name: 'Beban pajak penghasilan', amount: income.tax }], {
      label: 'Laba bersih',
      amount: income.net_profit,
    }),
  ];
}

function positionRows(position: Statements['position']): SheetCell[][] {
  return [
    ...reportRows([...position.current_assets, ...position.fixed_assets], {
      label: 'Jumlah aset',
      amount: position.total_assets,
    }),
    ...reportRows([...position.liabilities, ...position.equity], {
      label: 'Jumlah liabilitas dan ekuitas',
      amount: position.total_liabilities_equity,
    }),
  ];
}

function cashFlowRows(flow: CashFlow): SheetCell[][] {
  const activities = flow.activities.flatMap((activity) => [
    [heading(ACTIVITY_LABELS[activity.kind])],
    ...reportRows(
      activity.items.map((item) => ({ code: '', name: item.label, amount: item.amount })),
      { label: ACTIVITY_TOTALS[activity.kind], amount: activity.total },
    ),
  ]);
  return [
    ...activities,
    ...reportRows(
      [
        { code: '', name: 'Perubahan kas bersih', amount: flow.net_change },
        { code: '', name: 'Kas dan bank awal periode', amount: flow.beginning },
      ],
      { label: 'Kas dan bank akhir periode', amount: flow.ending },
    ),
  ];
}

export function statementsWorkbook(data: StatementsExport, meta: ExportMeta): Workbook {
  const notesHead = {
    name: 'Catatan',
    title: `Catatan atas Laporan Keuangan ${meta.businessName}`,
    note: periodNote(meta),
    headers: ['Butir', 'Uraian', 'Jumlah'],
    widths: [8, 70, 18],
  };
  return {
    sheets: [
      statementSheet('Laba Rugi', meta, incomeRows(data.statements.income)),
      statementSheet('Posisi Keuangan', meta, positionRows(data.statements.position)),
      statementSheet('Arus Kas', meta, cashFlowRows(data.cashFlow)),
      sheetOf(notesHead, notesRows(data.notes)),
    ],
  };
}

function agingAccountRows(account: AgingAccount): SheetCell[][] {
  return account.parties.map((party) => [
    text(`${account.code} ${account.name}`),
    text(partyName(party)),
    ...party.buckets.map(rupiah),
    rupiah(party.total),
  ]);
}

interface AgingPart {
  name: string;
  accounts: AgingAccount[];
}

function agingSheet(part: AgingPart, aging: Aging, meta: ExportMeta): Sheet {
  const head = {
    name: part.name,
    title: `${part.name} ${meta.businessName}`,
    note: `${agingSentence(aging)} Dibuat dari Tepati pada ${formatLocalDate(meta.today)}.`,
    headers: ['Akun', 'Pihak', ...bucketLabels(aging.bucket_days), 'Jumlah'],
    widths: AGING_WIDTHS,
  };
  return sheetOf(head, part.accounts.flatMap(agingAccountRows));
}

export function agingWorkbook(aging: Aging, meta: ExportMeta): Workbook {
  return {
    sheets: [
      agingSheet({ name: 'Umur Piutang', accounts: aging.receivables }, aging, meta),
      agingSheet({ name: 'Umur Utang', accounts: aging.payables }, aging, meta),
    ],
  };
}

function partnerRow(row: ProfitRow): SheetCell[] {
  if (row.kind === 'margin') return [text(row.label), ...row.amounts.map(percent)];
  if (row.kind === 'laba') {
    return [
      cell(row.label, 'totalText'),
      ...row.amounts.map((amount) => cell(amount, 'totalRupiah')),
    ];
  }
  return [text(row.label), ...row.amounts.map(rupiah)];
}

export function partnersWorkbook(report: PartnerReport, meta: ExportMeta): Workbook {
  const names = report.partners.map((partner) => partner.name);
  const head = {
    name: 'Laba per Toko',
    title: `Laba per toko ${meta.businessName}`,
    note: periodNote(meta),
    headers: ['Pos', ...names, 'Total'],
    widths: [PARTNER_NAME_WIDTH, ...[...names, 'Total'].map(() => PARTNER_VALUE_WIDTH)],
  };
  return { sheets: [sheetOf(head, profitMatrix(report).map(partnerRow))] };
}
