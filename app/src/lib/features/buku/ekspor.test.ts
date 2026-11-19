import { describe, expect, it } from 'vitest';
import { toXlsx } from '#lib/domain/xlsx.ts';
import { unzipStored } from '#lib/testing/unzip.ts';
import { journalWorkbook, trialWorkbook } from './ekspor-buku';
import { agingWorkbook, partnersWorkbook, statementsWorkbook } from './ekspor-laporan';
import type { JournalEntry, PartnerProfit, Statements } from './types';
import type { Aging, CashFlow, Notes } from './types-laporan';

const META = {
  businessName: 'Roti Mas Anton',
  period: { from: '2026-11-01', to: '2026-11-30' },
  today: '2026-11-18',
};

const ENTRY: JournalEntry = {
  id: 'e1',
  number: 'JU-2611-0001',
  date: '2026-11-02',
  kind: 'MANUAL',
  source_number: '',
  confirmation: 'SELF_RECORDED',
  description: '=HYPERLINK("https://contoh.test","klik")',
  reverses_id: null,
  is_reversed: false,
  lines: [
    { account: '1101', account_name: 'Kas', debit: 2000000, credit: 0, partnership_id: '' },
    {
      account: '3101',
      account_name: 'Modal pemilik',
      debit: 0,
      credit: 2000000,
      partnership_id: '',
    },
  ],
};

const TRIAL: Statements['trial'] = {
  rows: [{ code: '1101', name: 'Kas', debit: 2000000, credit: 0 }],
  total_debit: 2000000,
  total_credit: 2000000,
};

const STATEMENTS: Statements = {
  income: {
    revenue: [],
    total_revenue: 0,
    cogs: 0,
    gross_profit: 0,
    expenses: [],
    total_expenses: 0,
    operating_profit: 0,
    other: [],
    total_other: 0,
    profit_before_tax: 0,
    tax: 0,
    net_profit: 0,
  },
  position: {
    current_assets: [],
    total_current_assets: 0,
    fixed_assets: [],
    total_fixed_assets: 0,
    total_assets: 0,
    liabilities: [],
    total_liabilities: 0,
    equity: [],
    total_equity: 0,
    total_liabilities_equity: 0,
  },
  trial: TRIAL,
  confirmed_ratio_permil: 1000,
  entry_count: 1,
};

const FLOW: CashFlow = {
  period: META.period,
  beginning: 0,
  activities: [],
  net_change: 0,
  ending: 0,
};

const NOTES: Notes = {
  period: META.period,
  general: {
    name: 'Roti Mas Anton',
    form_label: 'Orang pribadi',
    address: 'Jl. Contoh 1',
    activity: 'Produsen',
    started_on: '2026-11-01',
  },
  statement: 'SAK EMKM.',
  basis: 'Dasar akrual.',
  policies: ['Kebijakan satu.'],
  cash: [{ code: '1101', name: 'Kas', amount: 2000000 }],
  receivables: [],
  inventory: [],
  fixed_assets: {
    rows: [],
    accumulated: { opening: 0, depreciation: 0, released: 0, closing: 0 },
    book_value: 0,
  },
  payables: [],
  bucket_days: [30, 60, 90],
  deposits: [],
  consigned: [],
  confirmed_ratio_permil: 1000,
};

function sheetXml(bytes: Uint8Array, index = 1): string {
  return unzipStored(bytes).get(`xl/worksheets/sheet${index}.xml`) ?? '';
}

describe('FR-AKT-18 ekspor Excel buku', () => {
  it('jurnal satu baris per baris jurnal', () => {
    const sheet = journalWorkbook([ENTRY], META).sheets[0];
    expect(sheet?.rows).toHaveLength(3 + ENTRY.lines.length);
    expect(sheet?.rows[2]?.map((cell) => cell.value)).toContain('Nama akun');
    expect(sheet?.frozenRows).toBe(3);
  });

  it('BR-AKT-36 keterangan jurnal berawalan sama dengan diberi apostrof', () => {
    const xml = sheetXml(toXlsx(journalWorkbook([ENTRY], META)));
    expect(xml).toContain("'=HYPERLINK");
    expect(xml).not.toContain('>=HYPERLINK');
  });

  it('laporan keuangan empat lembar', () => {
    const workbook = statementsWorkbook(
      { statements: STATEMENTS, cashFlow: FLOW, notes: NOTES },
      META,
    );
    expect(workbook.sheets.map((sheet) => sheet.name)).toEqual([
      'Laba Rugi',
      'Posisi Keuangan',
      'Arus Kas',
      'Catatan',
    ]);
    expect(workbook.sheets[0]?.rows[1]?.[0]?.value).toBe(
      'Periode 1 Nov 2026 sampai 30 Nov 2026. Dibuat dari Tepati pada 18 Nov 2026.',
    );
  });
});

describe('FR-AKT-18 ekspor Excel laporan lain', () => {
  it('neraca saldo ditutup baris jumlah', () => {
    const rows = trialWorkbook(TRIAL, META).sheets[0]?.rows ?? [];
    expect(rows.at(-1)?.map((cell) => cell.style)).toEqual([
      'totalText',
      'totalText',
      'totalRupiah',
      'totalRupiah',
    ]);
  });

  it('umur dua lembar dengan label kelompok', () => {
    const aging: Aging = {
      as_of: '2026-11-30',
      bucket_days: [30, 60, 90],
      totals: { receivables: 0, payables: 0, receivables_over_second: 0, payables_over_second: 0 },
      receivables: [],
      payables: [],
    };
    const workbook = agingWorkbook(aging, META);
    expect(workbook.sheets).toHaveLength(2);
    expect(workbook.sheets[0]?.rows[2]?.map((cell) => cell.value)).toContain('Lebih dari 90 hari');
  });
});

describe('FR-AKT-15 ekspor Excel laba per toko', () => {
  it('laba per toko memakai angka negatif untuk potongan dan persen untuk margin', () => {
    const partner: PartnerProfit = {
      partnership_id: 'p1',
      name: 'Warung Bu Sri',
      sales: 36000,
      commission: 4500,
      cogs: 23238,
      unsold: 2582,
      shrinkage: 0,
      compensation: 0,
      delivery: 0,
      profit: 5680,
      margin_permil: 158,
    };
    const rows =
      partnersWorkbook({ partners: [partner], total: partner }, META).sheets[0]?.rows ?? [];
    expect(rows[2]?.map((cell) => cell.value)).toEqual(['Pos', 'Warung Bu Sri', 'Total']);
    expect(rows[4]?.[1]).toEqual({ value: -4500, style: 'rupiah' });
    expect(rows.at(-1)?.[1]).toEqual({ value: 0.158, style: 'percent' });
  });
});
