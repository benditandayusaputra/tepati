import { describe, expect, it } from 'vitest';
import { EXPENSE_BARS_LIMIT, expensePoints, incomePoints, positionBars } from './grafik-keuangan';
import { incomeOf, positionOf } from './testing';

describe('FR-AKT-14 grafik ringkasan laporan keuangan', () => {
  it('ringkasan laba rugi memakai jumlah dari server tanpa hitung ulang', () => {
    const points = incomePoints(incomeOf({ net_profit: -2_000 }));
    expect(points.map((point) => [point.label, point.value])).toEqual([
      ['Pendapatan usaha', 100_000],
      ['Harga pokok penjualan', 40_000],
      ['Beban usaha', 15_000],
      ['Laba bersih', -2_000],
    ]);
    expect(points[3]?.valueLabel).toBe('-Rp2.000');
  });

  it('struktur posisi membandingkan aset dengan liabilitas dan ekuitas', () => {
    const bars = positionBars(positionOf());
    expect(bars.map((bar) => bar.valueLabel)).toEqual(['Rp100.000', 'Rp100.000']);
    expect(bars[1]?.slices.map((slice) => [slice.label, slice.value])).toEqual([
      ['Liabilitas', 30_000],
      ['Ekuitas', 70_000],
    ]);
  });

  it('beban terbesar diurutkan, dibatasi, dan beban negatif dilewati', () => {
    const rows = Array.from({ length: EXPENSE_BARS_LIMIT + 1 }, (_, index) => ({
      code: `61${index}`,
      name: `Beban ${index}`,
      amount: (index + 1) * 1_000,
    }));
    const points = expensePoints([...rows, { code: '6102', name: 'Koreksi', amount: -500 }]);
    expect(points).toHaveLength(EXPENSE_BARS_LIMIT);
    expect(points[0]?.label).toBe(`Beban ${EXPENSE_BARS_LIMIT}`);
    expect(points.some((point) => point.label === 'Koreksi')).toBe(false);
  });
});
