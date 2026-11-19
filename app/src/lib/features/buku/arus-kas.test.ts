import { describe, expect, it } from 'vitest';
import { cashFlowSentence } from './arus-kas';
import { cashFlowLines } from './lembar-keuangan';
import type { CashFlow } from './types-laporan';

const FLOW: CashFlow = {
  period: { from: '2026-11-01', to: '2026-11-30' },
  beginning: 50000,
  activities: [
    {
      kind: 'OPERATING',
      items: [
        { label: 'Penerimaan dari toko mitra', amount: 31500 },
        { label: 'Pembelian bahan dan kemasan', amount: -312500 },
      ],
      total: -281000,
    },
  ],
  net_change: 1119000,
  ending: 1169000,
};

describe('FR-AKT-22 arus kas metode langsung', () => {
  it('AK-13 kalimat perubahan kas', () => {
    expect(cashFlowSentence(FLOW)).toBe('Kas dan bank bertambah Rp1.119.000 pada periode ini.');
    expect(cashFlowSentence({ ...FLOW, net_change: -5000 })).toBe(
      'Kas dan bank berkurang Rp5.000 pada periode ini.',
    );
    expect(cashFlowSentence({ ...FLOW, net_change: 0 })).toMatch(/tidak berubah/);
  });

  it('baris aktivitas memakai label dan jumlah dari server', () => {
    const lines = cashFlowLines(FLOW, null).filter((line) => line.kind === 'pos');
    expect(lines.map((line) => [line.label, line.amount])).toEqual([
      ['Penerimaan dari toko mitra', 31500],
      ['Pembelian bahan dan kemasan', -312500],
      ['Kas dan bank awal periode', 50000],
    ]);
  });
});
