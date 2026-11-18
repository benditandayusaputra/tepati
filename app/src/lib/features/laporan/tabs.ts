import type { Side } from '#lib/features/dasbor/types.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import type { TabKey } from './types';

export const TABS_BY_ROLE: Record<Role, TabKey[]> = {
  penitip: ['penjualan', 'setoran', 'sanggahan', 'pembukuan'],
  toko: ['penjualan', 'harian', 'setoran', 'sanggahan', 'pembukuan'],
  jastiper: ['jastip', 'pembukuan'],
  pemesan: ['pengeluaran'],
};

export const TAB_LABELS: Record<TabKey, string> = {
  penjualan: 'Penjualan',
  harian: 'Rekap harian',
  setoran: 'Setoran',
  sanggahan: 'Sanggahan',
  jastip: 'Jastip per sesi',
  pengeluaran: 'Pengeluaran',
  pembukuan: 'Pembukuan',
};

export const PAGE_TITLES: Record<Role, string> = {
  penitip: 'Laporan',
  toko: 'Laporan',
  jastiper: 'Laporan',
  pemesan: 'Pengeluaran',
};

export function tabOf(url: URL, role: Role): TabKey {
  const tabs = TABS_BY_ROLE[role];
  const requested = url.searchParams.get('tab');
  return tabs.find((tab) => tab === requested) ?? tabs[0]!;
}

export function sideOf(role: Role): Side {
  return role === 'toko' ? 'STORE' : 'CONSIGNOR';
}
