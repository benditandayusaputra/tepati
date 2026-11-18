import { describe, expect, it } from 'vitest';
import { dueMonths, isOverdue, limitMessage, taxKpis, taxRows, taxStatusLabel } from './pajak';
import type { TaxMonth, TaxYear } from './types-laporan';

function monthOf(overrides: Partial<TaxMonth>): TaxMonth {
  return {
    month: '2026-10',
    revenue: 680000,
    cumulative_before: 0,
    taxable_base: 680000,
    tax: 3400,
    status: 'RECORDED',
    due_on: '2026-11-15',
    paid_on: null,
    paid_amount: 0,
    ntpn: '',
    ...overrides,
  };
}

const YEAR: TaxYear = {
  year: 2026,
  taxpayer_form: 'SOLE_COMPANY',
  is_eligible: true,
  notice: 'NONE',
  limit: 'NONE',
  cumulative_revenue: 680000,
  limit_amount: 4800000000,
  limit_permil: 0,
  due_day: 15,
  total_tax: 3400,
  unpaid_tax: 3400,
  months: [
    monthOf({ month: '2026-09', status: 'PAID', paid_on: '2026-10-12', ntpn: '0123456789ABCDEF' }),
    monthOf({}),
    monthOf({ month: '2026-11', status: 'NOT_DUE' }),
  ],
};

describe('FR-AKT-21 PPh final UMKM', () => {
  it('status disetor memuat tanggal dan NTPN', () => {
    expect(taxStatusLabel(YEAR.months[0]!)).toBe('Disetor 12 Okt 2026, NTPN 0123456789ABCDEF');
    expect(taxStatusLabel(YEAR.months[1]!)).toBe('Belum disetor');
  });

  it('BR-AKT-44 masa yang perlu disetor dan lewat tempo', () => {
    expect(dueMonths(YEAR).map((month) => month.month)).toEqual(['2026-10']);
    expect(isOverdue(YEAR.months[1]!, '2026-11-16')).toBe(true);
    expect(isOverdue(YEAR.months[1]!, '2026-11-15')).toBe(false);
  });

  it('baris tabel dengan nilai urut angka', () => {
    const row = taxRows(YEAR)[1];
    expect(row?.cells).toMatchObject({ masa: 'Oktober 2026', pph: 'Rp3.400' });
    expect(row?.sortValues?.pph).toBe(3400);
  });

  it('BR-AKT-43 peringatan batas peredaran bruto', () => {
    expect(limitMessage(YEAR)).toBe('');
    expect(limitMessage({ ...YEAR, limit: 'NEAR_LIMIT', limit_permil: 812 })).toBe(
      'Peredaran bruto tahun ini sudah 81,2% dari batas Rp4.800.000.000.',
    );
    expect(limitMessage({ ...YEAR, limit: 'OVER_LIMIT' })).toMatch(/melewati Rp4\.800\.000\.000/);
  });

  it('KPI belum disetor memberi peringatan', () => {
    expect(taxKpis(YEAR)[2]).toMatchObject({ value: 'Rp3.400', tone: 'peringatan' });
  });
});
