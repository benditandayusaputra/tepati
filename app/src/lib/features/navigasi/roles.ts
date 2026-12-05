import type { IconName } from '#lib/ui/ikon.ts';

export type Role = 'penitip' | 'toko' | 'jastiper' | 'pemesan';

export interface NavItem {
  label: string;
  href: string;
  icon: IconName;
  alsoMatches?: string[];
}

export interface NavGroup {
  label: string;
  items: NavItem[];
}

export interface RoleNavigation {
  groups: NavGroup[];
  primary: NavItem[];
}

export interface CurrentPlace {
  group: string;
  item: NavItem;
}

const HOME: NavItem = { label: 'Dashboard', href: '/app', icon: 'beranda' };
const TASKS: NavItem = { label: 'Tugas', href: '/app/tugas', icon: 'jam' };
const PARTNERS: NavItem = { label: 'Mitra', href: '/app/mitra', icon: 'mitra' };
const DISPUTES: NavItem = { label: 'Sanggahan', href: '/app/sanggahan', icon: 'masalah-sisa' };
const STOCK: NavItem = { label: 'Stok', href: '/app/stok', icon: 'kotak' };
const DROPS: NavItem = { label: 'Titipan', href: '/app/titipan', icon: 'struk' };
const COUNTS_AND_SETTLEMENTS: NavItem = {
  label: 'Hitung sisa dan setoran',
  href: '/app/hitung',
  icon: 'hitung-sisa',
  alsoMatches: ['/app/setoran'],
};
const PROPOSALS: NavItem = { label: 'Ajuan', href: '/app/ajuan', icon: 'perjanjian' };
const DOCUMENTS: NavItem = { label: 'Dokumen', href: '/app/dokumen', icon: 'segel' };
const DELIVERY: NavItem = { label: 'Antar', href: '/app/antar', icon: 'antar' };
const SESSIONS: NavItem = { label: 'Sesi', href: '/app/jastip/sesi', icon: 'tas' };
const INCOMING: NavItem = { label: 'Pesanan', href: '/app/jastip/pesanan', icon: 'struk' };
const MONEY: NavItem = { label: 'Uang', href: '/app/jastip/uang', icon: 'dompet' };
const NEW_SESSION: NavItem = { label: 'Buka sesi', href: '/app/jastip/sesi/baru', icon: 'tambah' };
const ORDERS: NavItem = { label: 'Pesanan saya', href: '/app/jastip/pesanan', icon: 'struk' };
const FIND_JASTIP: NavItem = { label: 'Cari jastip', href: '/app/jastip/cari', icon: 'keranjang' };
const REPORTS: NavItem = { label: 'Laporan', href: '/app/laporan', icon: 'laporan' };

const LEDGER: NavGroup = {
  label: 'Buku',
  items: [
    { label: 'Ringkasan buku', href: '/app/buku', icon: 'buku' },
    REPORTS,
    { label: 'Laporan keuangan', href: '/app/buku/laporan', icon: 'pembukuan' },
  ],
};

const OPEN_BUSINESS: NavItem = { label: 'Buka usaha', href: '/app/usaha/baru', icon: 'toko' };

export const NAVIGATION: Record<Role, RoleNavigation> = {
  penitip: {
    groups: [
      {
        label: 'Ruang kerja',
        items: [HOME, TASKS, PARTNERS, DELIVERY, DROPS, COUNTS_AND_SETTLEMENTS, DISPUTES],
      },
      {
        label: 'Kelola usaha',
        items: [
          { label: 'Produk', href: '/app/produk', icon: 'keranjang' },
          STOCK,
          PROPOSALS,
          DOCUMENTS,
        ],
      },
      LEDGER,
    ],
    primary: [HOME, PARTNERS, DELIVERY, COUNTS_AND_SETTLEMENTS],
  },
  toko: {
    groups: [
      {
        label: 'Ruang kerja',
        items: [HOME, TASKS, PARTNERS, DROPS, COUNTS_AND_SETTLEMENTS, DISPUTES],
      },
      {
        label: 'Kelola usaha',
        items: [
          STOCK,
          PROPOSALS,
          { label: 'Jadwal toko', href: '/app/jadwal', icon: 'kalender' },
          DOCUMENTS,
        ],
      },
      LEDGER,
    ],
    primary: [HOME, PARTNERS, DROPS, COUNTS_AND_SETTLEMENTS],
  },
  jastiper: {
    groups: [
      { label: 'Ruang kerja', items: [HOME, TASKS, SESSIONS, INCOMING, MONEY] },
      { label: 'Kelola usaha', items: [NEW_SESSION, DOCUMENTS] },
      LEDGER,
    ],
    primary: [HOME, SESSIONS, INCOMING, MONEY],
  },
  pemesan: {
    groups: [
      {
        label: 'Belanja',
        items: [HOME, FIND_JASTIP, ORDERS, { ...REPORTS, label: 'Pengeluaran' }, TASKS],
      },
      { label: 'Akun', items: [OPEN_BUSINESS] },
    ],
    primary: [HOME, FIND_JASTIP, { ...ORDERS, label: 'Pesanan' }, TASKS],
  },
};

export const ROLE_LABEL: Record<Role, string> = {
  penitip: 'Penitip',
  toko: 'Toko',
  jastiper: 'Jastiper',
  pemesan: 'Pemesan',
};

function prefixLength(prefix: string, pathname: string): number {
  const matches = pathname === prefix || pathname.startsWith(`${prefix}/`);
  return matches ? prefix.length : -1;
}

function matchLength(item: NavItem, pathname: string): number {
  if (item.href === HOME.href) return pathname === HOME.href ? item.href.length : -1;
  const prefixes = [item.href, ...(item.alsoMatches ?? [])];
  return Math.max(...prefixes.map((prefix) => prefixLength(prefix, pathname)));
}

export function currentPlace(groups: NavGroup[], pathname: string): CurrentPlace | null {
  const candidates = groups.flatMap((group) =>
    group.items.map((item) => ({
      place: { group: group.label, item },
      length: matchLength(item, pathname),
    })),
  );
  const best = candidates.reduce<(typeof candidates)[number] | null>(
    (winner, candidate) => (candidate.length > (winner?.length ?? -1) ? candidate : winner),
    null,
  );
  return best && best.length >= 0 ? best.place : null;
}

export function isMenuPage(place: CurrentPlace | null, pathname: string): boolean {
  if (!place) return false;
  return [place.item.href, ...(place.item.alsoMatches ?? [])].includes(pathname);
}

const TITLE_SUFFIX = ': Tepati';

export function pageTitleOf(documentTitle: string): string {
  return documentTitle.endsWith(TITLE_SUFFIX)
    ? documentTitle.slice(0, -TITLE_SUFFIX.length)
    : documentTitle;
}

export function isCurrentItem(item: NavItem, pathname: string, groups: NavGroup[]): boolean {
  return currentPlace(groups, pathname)?.item.href === item.href;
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
