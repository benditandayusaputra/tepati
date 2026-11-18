import { describe, expect, it } from 'vitest';
import { sortRows } from '#lib/domain/tabel.ts';
import {
  agingColumns,
  agingRows,
  agingSentence,
  bucketLabels,
  notesPartyRows,
  partyLabelOf,
} from './umur';
import type { Aging, AgingAccount } from './types-laporan';

const ACCOUNT: AgingAccount = {
  code: '1201',
  name: 'Piutang toko mitra',
  total: 36500,
  buckets: [36500, 0, 0, 0],
  parties: [
    {
      key: 'a',
      kind: 'PARTNER',
      name: 'Kantin Pak Darto',
      total: 5000,
      buckets: [5000, 0, 0, 0],
      oldest_date: null,
    },
    {
      key: 'b',
      kind: 'PARTNER',
      name: 'Warung Bu Sri',
      total: 31500,
      buckets: [31500, 0, 0, 0],
      oldest_date: '2026-11-02',
    },
  ],
};

const AGING: Aging = {
  as_of: '2026-11-30',
  bucket_days: [30, 60, 90],
  totals: {
    receivables: 37000,
    payables: 0,
    receivables_over_second: 32000,
    payables_over_second: 0,
  },
  receivables: [ACCOUNT],
  payables: [],
};

describe('AK-15 umur piutang dan utang', () => {
  it('label kelompok umur dari batas server', () => {
    expect(bucketLabels([30, 60, 90])).toEqual([
      '0 sampai 30 hari',
      '31 sampai 60 hari',
      '61 sampai 90 hari',
      'Lebih dari 90 hari',
    ]);
  });

  it('kalimat dari jumlah server saja', () => {
    expect(agingSentence(AGING)).toBe(
      'Piutang Rp37.000. Rp32.000 di antaranya lebih dari 60 hari.',
    );
    const empty = { ...AGING, totals: { ...AGING.totals, receivables: 0 } };
    expect(agingSentence(empty)).toBe('Tidak ada piutang terbuka per 30 Nov 2026.');
  });

  it('enam kolom dengan pihak di depan dan jumlah di belakang', () => {
    const columns = agingColumns(bucketLabels([30, 60, 90]), partyLabelOf(ACCOUNT));
    expect(columns.map((column) => column.key)).toEqual([
      'pihak',
      'b0',
      'b1',
      'b2',
      'b3',
      'jumlah',
    ]);
    expect(columns[0]?.label).toBe('Mitra');
  });
});

describe('AK-15 tabel umur', () => {
  it('urut jumlah memakai angka, bukan teks', () => {
    const sorted = sortRows(agingRows(ACCOUNT), { key: 'jumlah', direction: 'descending' });
    expect(sorted.map((row) => row.cells.jumlah)).toEqual(['Rp31.500', 'Rp5.000']);
  });

  it('FR-AKT-14 catatan butir 5 menyebut umur tertua', () => {
    const rows = notesPartyRows([ACCOUNT], bucketLabels([30, 60, 90]));
    expect(rows[1]?.cells).toEqual({
      pihak: 'Warung Bu Sri, Piutang toko mitra',
      jumlah: 'Rp31.500',
      umur: '0 sampai 30 hari',
    });
  });
});
