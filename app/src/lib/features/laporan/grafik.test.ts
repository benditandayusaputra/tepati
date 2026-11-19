import { describe, expect, it } from 'vitest';
import { partnerShareBars, SHARE_BARS_LIMIT } from './penjualan';
import { paymentBars } from './setoran';
import { figures, salesReport, settlementReport } from './testing';

describe('FR-RPT-04 bagi hasil per mitra sebagai grafik tumpuk', () => {
  it('mitra diurutkan menurut omzet, dibatasi, dan dibagi dua bagian', () => {
    const report = salesReport('STORE');
    report.partners = Array.from({ length: SHARE_BARS_LIMIT + 2 }, (_, index) => ({
      ...figures({ gross_amount: index * 1000 }),
      partner_org_id: `p${index}`,
      partner_name: `Mitra ${index}`,
      paid_amount: 0,
    }));
    const bars = partnerShareBars(report);
    expect(bars).toHaveLength(SHARE_BARS_LIMIT);
    expect(bars[0]?.label).toBe(`Mitra ${SHARE_BARS_LIMIT + 1}`);
    expect(bars[0]?.slices.map((slice) => slice.key)).toEqual(['consignor', 'store']);
  });
});

describe('FR-RPT-06 tagihan Setoran terbayar dan sisa per status', () => {
  it('setiap status menjadi batang dengan bagian terbayar dan sisa dari server', () => {
    const bars = paymentBars(settlementReport());
    expect(bars[0]).toMatchObject({ key: 'ISSUED', valueLabel: 'Rp7.000' });
    expect(bars[0]?.slices.map((slice) => [slice.label, slice.value])).toEqual([
      ['Terbayar', 0],
      ['Sisa', 7000],
    ]);
  });
});
