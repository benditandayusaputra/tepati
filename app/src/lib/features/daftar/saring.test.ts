import { describe, expect, it } from 'vitest';
import type { Task } from '#lib/features/titip/records.ts';
import type {
  Holding,
  PartnershipSummary,
  Product,
  ProposalSummary,
} from '#lib/features/titip/types.ts';
import {
  filterHoldings,
  filterPartnerships,
  filterProducts,
  filterProposals,
  filterTasks,
} from './saring';

function partnership(name: string, status: PartnershipSummary['status']): PartnershipSummary {
  return { id: name, partner_name: name, status } as PartnershipSummary;
}

function proposal(number: string, isIncoming: boolean): ProposalSummary {
  return {
    id: number,
    number,
    other_name: 'Warung Bu Sri',
    status: 'OPEN',
    is_incoming: isIncoming,
  } as ProposalSummary;
}

function product(name: string, overrides: Partial<Product>): Product {
  return {
    id: name,
    name,
    category_code: 'FOOD',
    is_archived: false,
    is_seeking_stores: false,
    ...overrides,
  } as Product;
}

function holding(product: string, partner: string, status: Holding['status']): Holding {
  return {
    product_id: product,
    product_name: product,
    partnership_id: partner,
    partner_name: partner,
    status,
  } as Holding;
}

const names = <T>(items: T[], name: (item: T) => string) => items.map(name);

describe('FR-PRT-01 saring mitra', () => {
  it('menurut nama dan status', () => {
    const items = [partnership('Warung Bu Sri', 'ACTIVE'), partnership('Kios Ani', 'ENDED')];
    const byName = filterPartnerships(items, { q: 'bu sri', status: '' });
    expect(names(byName, (item) => item.partner_name)).toEqual(['Warung Bu Sri']);
    const byStatus = filterPartnerships(items, { q: '', status: 'ENDED' });
    expect(names(byStatus, (item) => item.partner_name)).toEqual(['Kios Ani']);
  });
});

describe('FR-PRD-05 saring produk', () => {
  it('menurut keadaan dan kategori', () => {
    const items = [
      product('Roti', {}),
      product('Keripik', { is_seeking_stores: true, category_code: 'SNACK' }),
      product('Lama', { is_archived: true, is_seeking_stores: true }),
    ];
    expect(names(filterProducts(items, { keadaan: 'cari' }), (item) => item.name)).toEqual([
      'Keripik',
    ]);
    expect(names(filterProducts(items, { keadaan: 'arsip' }), (item) => item.name)).toEqual([
      'Lama',
    ]);
    expect(names(filterProducts(items, { kategori: 'FOOD' }), (item) => item.name)).toEqual([
      'Roti',
      'Lama',
    ]);
  });
});

describe('FR-PRP-08 saring ajuan menurut arah', () => {
  it('masuk dan keluar dari penulis revisi pertama', () => {
    const items = [proposal('AJ-1', true), proposal('AJ-2', false)];
    expect(names(filterProposals(items, { arah: 'masuk' }), (item) => item.number)).toEqual([
      'AJ-1',
    ]);
    expect(names(filterProposals(items, { arah: 'keluar' }), (item) => item.number)).toEqual([
      'AJ-2',
    ]);
    expect(filterProposals(items, { arah: '', q: 'aj-2' })).toHaveLength(1);
  });
});

describe('FR-STK-02 saring stok gabungan', () => {
  it('menurut teks, mitra, dan tanda', () => {
    const items = [
      holding('Roti', 'p1', 'SAFE'),
      holding('Keripik', 'p2', 'EXPIRED'),
      holding('Roti', 'p2', 'NEAR_EXPIRY'),
    ];
    expect(filterHoldings(items, { q: 'roti' })).toHaveLength(2);
    expect(filterHoldings(items, { mitra: 'p2' })).toHaveLength(2);
    expect(filterHoldings(items, { tanda: 'EXPIRED' })).toEqual([items[1]]);
  });
});

describe('FR-DSH-03 saring tugas menurut kelompok', () => {
  it('hanya kelompok yang dipilih', () => {
    const tasks = [{ group: 'Uang' }, { group: 'Antar dan jadwal' }] as Task[];
    expect(filterTasks(tasks, { kelompok: 'Uang' })).toEqual([tasks[0]]);
    expect(filterTasks(tasks, { kelompok: '' })).toEqual(tasks);
  });
});
