import { describe, expect, it } from 'vitest';
import {
  accountLabel,
  activeOptions,
  cashOptions,
  groupAccounts,
  matchesAccount,
  parentOptions,
} from './akun';
import { accountOf } from './testing';

const ACCOUNTS = [
  accountOf({ code: '1101', name: 'Kas', is_cash: true }),
  accountOf({ code: '1102', name: 'Bank dan dompet digital', is_cash: true }),
  accountOf({
    code: '1102.01',
    name: 'BCA usaha',
    parent_code: '1102',
    is_system: false,
    is_cash: true,
  }),
  accountOf({
    code: '1102.02',
    name: 'GoPay',
    parent_code: '1102',
    is_system: false,
    is_cash: true,
    is_active: false,
  }),
  accountOf({ code: '6105', name: 'Beban listrik, air, dan gas', group: 'EXPENSE' }),
];

describe('FR-AKT-03 bagan akun dan subakun', () => {
  it('label akun kode lalu nama', () => {
    expect(accountLabel({ code: '1102.01', name: 'BCA usaha' })).toBe('1102.01 BCA usaha');
  });

  it('kelompok mengikuti urutan bagan', () => {
    expect(groupAccounts(ACCOUNTS).map((group) => group.label)).toEqual([
      'Aset lancar',
      'Beban usaha',
    ]);
  });

  it('induk hanya akun bawaan yang aktif', () => {
    expect(parentOptions(ACCOUNTS).map((option) => option.value)).toEqual(['1101', '1102', '6105']);
  });

  it('BR-AKT-02 pilihan kas tanpa subakun nonaktif', () => {
    expect(cashOptions(ACCOUNTS).map((option) => option.label)).toEqual([
      '1101 Kas',
      '1102 Bank dan dompet digital',
      '1102.01 BCA usaha',
    ]);
    expect(activeOptions(ACCOUNTS)).toHaveLength(4);
  });

  it('cari akun lewat kode atau nama', () => {
    expect(ACCOUNTS.filter((account) => matchesAccount(account, 'bca'))).toHaveLength(1);
    expect(ACCOUNTS.filter((account) => matchesAccount(account, '1102'))).toHaveLength(3);
  });
});
