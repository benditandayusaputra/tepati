import { describe, expect, it } from 'vitest';
import { menuSections, monthPoints, summaryKpis, summarySentence, taxAdvice } from './ringkasan';
import type { BookSummary } from './types-laporan';

function summaryOf(overrides: Partial<BookSummary> = {}): BookSummary {
  return {
    period: { from: '2026-11-01', to: '2026-11-17' },
    cash: 1250000,
    receivables: 300000,
    payables: 120000,
    revenue: 680000,
    net_profit: 123000,
    confirmed_ratio_permil: 875,
    entry_count: 1042,
    trial_debit: 4812300,
    trial_credit: 4812300,
    months: [],
    tax_due: null,
    ...overrides,
  };
}

describe('18A Buku beranda', () => {
  it('kalimat pendapatan dan laba', () => {
    expect(summarySentence(summaryOf())).toBe(
      'Bulan ini pendapatan Rp680.000 dan laba bersih Rp123.000.',
    );
    expect(summarySentence(summaryOf({ net_profit: -5000 }))).toBe(
      'Bulan ini pendapatan Rp680.000 dan rugi Rp5.000.',
    );
    expect(summarySentence(summaryOf({ revenue: 0 }))).toMatch(/^Belum ada pendapatan/);
  });

  it('enam KPI dengan utang menurut peran', () => {
    const kpis = summaryKpis(summaryOf({ net_profit: -1 }), 'STORE');
    expect(kpis.map((kpi) => kpi.label)).toEqual([
      'Kas dan bank',
      'Pendapatan bulan ini',
      'Laba bersih bulan ini',
      'Piutang',
      'Utang',
      'Jurnal bulan ini',
    ]);
    expect(kpis[0]?.caption).toBe('Per 17 Nov 2026');
    expect(kpis[2]).toMatchObject({ caption: 'Rugi', tone: 'bahaya' });
    expect(kpis[4]?.caption).toBe('Termasuk utang kepada penitip');
    expect(kpis[5]?.value).toBe('1.042');
  });
});

describe('INS-17 grafik, saran, dan menu buku', () => {
  it('titik grafik per bulan', () => {
    const points = monthPoints([{ month: '2026-06', revenue: 5000 }]);
    expect(points[0]).toMatchObject({ label: 'Juni 2026', tick: 'Jun', valueLabel: 'Rp5.000' });
  });

  it('INS-17 saran setor PPh final', () => {
    const due = { month: '2026-10', amount: 3400, due_on: '2026-11-15', is_overdue: false };
    expect(taxAdvice(due)).toMatchObject({
      title: 'Setor PPh final Oktober 2026',
      body: 'Perkiraan Rp3.400, jatuh tempo 15 Nov 2026.',
      href: '/app/buku/pajak?tahun=2026',
    });
    expect(taxAdvice({ ...due, is_overdue: true }).body).toBe(
      'Perkiraan Rp3.400 sudah lewat jatuh tempo 15 Nov 2026.',
    );
  });

  it('menu toko tanpa bahan dan laba per toko', () => {
    const labels = menuSections('STORE').flatMap((section) => section.links.map((l) => l.label));
    expect(labels).toContain('PPh final');
    expect(labels).not.toContain('Bahan');
    expect(labels).not.toContain('Laba per toko');
    const consignor = menuSections('CONSIGNOR').flatMap((section) => section.links);
    expect(consignor).toHaveLength(13);
  });

  it('bagian Catat tanpa jurnal manual dan aset tetap', () => {
    const labels = menuSections('CONSIGNOR').flatMap((section) =>
      section.links.map((l) => l.label),
    );
    expect(labels).not.toContain('Jurnal manual');
    expect(labels).not.toContain('Aset tetap');
    expect(menuSections('STORE').map((section) => section.title)).toContain('Laporan pembukuan');
  });
});
