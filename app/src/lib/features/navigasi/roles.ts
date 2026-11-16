import type { IconName } from '#lib/ui/ikon.ts';

export type Role = 'penitip' | 'toko' | 'jastiper' | 'pemesan';

export interface NavItem {
  label: string;
  href: string;
  icon: IconName;
}

const ACCOUNT: NavItem = { label: 'Akun', href: '/app/pengaturan', icon: 'akun' };
const HOME: NavItem = { label: 'Beranda', href: '/app', icon: 'beranda' };
const PARTNERS: NavItem = { label: 'Mitra', href: '/app/mitra', icon: 'mitra' };
const LEDGER: NavItem = { label: 'Buku', href: '/app/buku', icon: 'buku' };

export const NAVIGATION: Record<Role, NavItem[]> = {
  penitip: [HOME, PARTNERS, { label: 'Antar', href: '/app/antar', icon: 'antar' }, LEDGER, ACCOUNT],
  toko: [HOME, { label: 'Catat', href: '/app/catat', icon: 'catat' }, PARTNERS, LEDGER, ACCOUNT],
  jastiper: [
    HOME,
    { label: 'Sesi', href: '/app/sesi', icon: 'tas' },
    { label: 'Belanja', href: '/app/belanja', icon: 'keranjang' },
    { label: 'Uang', href: '/app/jastip/uang', icon: 'dompet' },
    ACCOUNT,
  ],
  pemesan: [
    { label: 'Jastip', href: '/jastip', icon: 'tas' },
    { label: 'Pesanan', href: '/app/pesanan', icon: 'struk' },
    { label: 'Tugas', href: '/app/tugas', icon: 'catat' },
    { label: 'Pindai', href: '/app/pindai', icon: 'pindai' },
    ACCOUNT,
  ],
};

export function isCurrentItem(item: NavItem, pathname: string): boolean {
  if (item.href === HOME.href) return pathname === HOME.href;
  return pathname === item.href || pathname.startsWith(`${item.href}/`);
}

export type OrganizationType = 'STORE' | 'CONSIGNOR' | 'JASTIPER';

const ROLE_OF_TYPE: Record<OrganizationType, Role> = {
  STORE: 'toko',
  CONSIGNOR: 'penitip',
  JASTIPER: 'jastiper',
};

export function roleOf(type: OrganizationType | null): Role {
  return type ? ROLE_OF_TYPE[type] : 'pemesan';
}
