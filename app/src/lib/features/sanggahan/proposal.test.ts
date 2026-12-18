import { describe, expect, it } from 'vitest';
import { changedProposal, proposalRows } from './proposal';

const lines = [
  { key: 'roti', label: 'Roti Manis', recorded: 2 },
  { key: 'kue', label: 'Kue Bawang', recorded: 5 },
];

describe('FR-DSP-01 usulan koreksi terstruktur', () => {
  it('hanya mengirim baris yang berubah dan berupa bilangan bulat', () => {
    expect(changedProposal(lines, { roti: '1', kue: '5' })).toEqual({ roti: 1 });
    expect(changedProposal(lines, { roti: ' ', kue: '4.5' })).toEqual({});
    expect(changedProposal(lines, { roti: 1, kue: null })).toEqual({ roti: 1 });
  });

  it('menampilkan baris usulan dengan angka tercatat', () => {
    expect(proposalRows(lines, { roti: 1 })).toEqual([
      { label: 'Roti Manis', recorded: '2', proposed: '1' },
    ]);
  });

  it('nilai Setoran tampil dalam rupiah', () => {
    const amount = { key: 'amount', label: 'Nilai Setoran', recorded: 29750 };
    expect(proposalRows([amount], { amount: 28000 })).toEqual([
      { label: 'Nilai Setoran', recorded: 'Rp29.750', proposed: 'Rp28.000' },
    ]);
  });
});
