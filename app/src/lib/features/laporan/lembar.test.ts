import { describe, expect, it } from 'vitest';
import { workbookOf } from '#lib/domain/laporan.ts';
import { dailySheet } from './harian';
import { jastipSheet } from './jastip';
import { spendingSheet } from './pengeluaran';
import { disputeSheet, progressSlices } from './sanggahan';
import { settlementSheet } from './setoran';
import {
  disputeReport,
  jastipReport,
  salesReport,
  settlementReport,
  spendingReport,
} from './testing';

describe('FR-RPT-01 rekap harian toko', () => {
  it('memuat kolom Sudah dibayar dengan keterangan tanggal bayar dan kalimat bertanggal', () => {
    const sheet = dailySheet(
      { ...salesReport(), period: { from: '2026-11-17', to: '2026-11-17' } },
      'A',
    );
    expect(sheet.blocks[0]?.columns.map((column) => column.label)).toContain('Sudah dibayar');
    expect(sheet.kpis[3]).toMatchObject({
      label: 'Sudah dibayar',
      caption: 'Pembayaran bertanggal hari itu',
    });
    expect(sheet.lead.startsWith('17 Nov 2026: masuk 10 unit')).toBe(true);
  });
});

describe('FR-RPT-06 BR-STL-24 laporan Setoran', () => {
  it('baris status memakai label Setoran dan blok umur lima baris dengan tanggal hitung', () => {
    const [status, aging] = settlementSheet(settlementReport(), 'STORE', 'A').blocks;
    expect(status?.rows.map((row) => row.values.name)).toEqual([
      'Belum dibayar',
      'Dibayar sebagian',
      'Lunas',
      'Disanggah',
    ]);
    expect(aging?.rows).toHaveLength(5);
    expect(aging?.note).toContain('17 Nov 2026');
  });

  it('sisa tagihan berwarna bahaya bila ada yang lewat tempo', () => {
    expect(settlementSheet(settlementReport(1), 'STORE', 'A').kpis[2]?.tone).toBe('bahaya');
    expect(settlementSheet(settlementReport(), 'STORE', 'A').kpis[2]?.tone).toBe('umum');
  });

  it('Kompensasi berdiri sendiri sebagai angka, kolom, dan baris Ringkasan di Excel', () => {
    const sheet = settlementSheet(settlementReport(), 'CONSIGNOR', 'A');
    expect(sheet.kpis.map((kpi) => kpi.label)).toContain('Kompensasi');
    expect(sheet.blocks[2]?.columns.map((column) => column.label)).toContain('Kompensasi');
    const rows = workbookOf(sheet).sheets[0]?.rows ?? [];
    expect(rows.some((row) => row[0]?.value === 'Kompensasi' && row[1]?.value === 5000)).toBe(true);
  });

  it('angka terbayar disebut Terbayar, bukan Sudah dibayar', () => {
    const labels = settlementSheet(settlementReport(), 'STORE', 'A').kpis.map((kpi) => kpi.label);
    expect(labels).toContain('Terbayar');
    expect(labels).not.toContain('Sudah dibayar');
  });
});

describe('FR-RPT-10 laporan sanggahan', () => {
  it('hasil diurutkan menurut daftar status dan rata-rata kosong ditulis Belum ada', () => {
    const sheet = disputeSheet(disputeReport(), 'A');
    expect(sheet.blocks[0]?.rows.map((row) => row.key)).toEqual(['OPEN', 'WITHDRAWN']);
    expect(sheet.kpis[3]?.value).toBeNull();
    expect(disputeSheet(disputeReport(30), 'A').lead).toContain('1 hari 6 jam');
  });

  it('donat selesai dan masih berjalan', () => {
    expect(progressSlices(disputeReport()).map((slice) => [slice.label, slice.value])).toEqual([
      ['Selesai', 1],
      ['Masih berjalan', 2],
    ]);
  });
});

describe('FR-RPT-07 laporan jastip per sesi', () => {
  it('label sesi memuat kode, kolom Wanprestasi membaca defaulted_orders, total sama', () => {
    const block = jastipSheet(jastipReport(), 'Jastip Laras').blocks[0];
    expect(block?.rows[0]?.values.name).toBe('Titip oleh-oleh Surabaya (SBY-1124)');
    const defaulted = block?.columns.find((column) => column.label === 'Wanprestasi');
    expect(block?.rows[0]?.values[defaulted?.key ?? '']).toBe(1);
    expect(block?.total?.values).toMatchObject({ orders: 3, fee: 15000 });
  });

  it('FR-RPT-07 kompensasi wanprestasi di kolom, total, dan KPI', () => {
    const sheet = jastipSheet(jastipReport(), 'Jastip Laras');
    const block = sheet.blocks[0];
    const column = block?.columns.find((item) => item.label === 'Kompensasi wanprestasi');
    expect(block?.rows[0]?.values[column?.key ?? '']).toBe(15000);
    expect(block?.total?.values[column?.key ?? '']).toBe(15000);
    expect(sheet.kpis.find((item) => item.label === 'Kompensasi wanprestasi')?.value).toBe(15000);
  });
});

describe('FR-RPT-09 pengeluaran pemesan', () => {
  it('dua blok, bulan ditulis penuh, dan masih di jastiper dari held_amount', () => {
    const sheet = spendingSheet(spendingReport(), 'Dimas');
    expect(sheet.blocks).toHaveLength(2);
    expect(sheet.blocks[1]?.columns[0]?.kind).toBe('month');
    expect(sheet.kpis[3]).toMatchObject({ label: 'Masih di jastiper', value: 250000 });
  });
});
