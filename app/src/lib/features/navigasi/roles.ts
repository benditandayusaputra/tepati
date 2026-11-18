import type { IconName } from '#lib/ui/ikon.ts';

export type Role = 'penitip' | 'toko' | 'jastiper' | 'pemesan';

export interface NavItem {
  label: string;
  href: string;
  icon: IconName;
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

const HOME: NavItem = { label: 'Beranda', href: '/app', icon: 'beranda' };
const TASKS: NavItem = { label: 'Tugas', href: '/app/tugas', icon: 'jam' };
const PARTNERS: NavItem = { label: 'Mitra', href: '/app/mitra', icon: 'mitra' };
const SETTLEMENTS: NavItem = { label: 'Setoran', href: '/app/setoran', icon: 'dompet' };
const DISPUTES: NavItem = { label: 'Sanggahan', href: '/app/sanggahan', icon: 'masalah-sisa' };
const STOCK: NavItem = { label: 'Stok', href: '/app/stok', icon: 'kotak' };
const DROPS: NavItem = { label: 'Titipan', href: '/app/titipan', icon: 'struk' };
const COUNTS: NavItem = { label: 'Hitung Sisa', href: '/app/hitung', icon: 'hitung-sisa' };
const PROPOSALS: NavItem = { label: 'Ajuan', href: '/app/ajuan', icon: 'perjanjian' };
const DOCUMENTS: NavItem = { label: 'Dokumen', href: '/app/dokumen', icon: 'segel' };
const DELIVERY: NavItem = { label: 'Antar', href: '/app/antar', icon: 'antar' };
const RECORD: NavItem = { label: 'Catat titipan', href: '/app/catat', icon: 'catat' };
const SESSIONS: NavItem = { label: 'Sesi', href: '/app/jastip/sesi', icon: 'tas' };
const SHOPPING: NavItem = { label: 'Belanja', href: '/app/jastip/belanja', icon: 'keranjang' };
const INCOMING: NavItem = { label: 'Pesanan', href: '/app/jastip/pesanan', icon: 'struk' };
const MONEY: NavItem = { label: 'Uang', href: '/app/jastip/uang', icon: 'dompet' };
const NEW_SESSION: NavItem = { label: 'Buka sesi', href: '/app/jastip/sesi/baru', icon: 'tambah' };
const ORDERS: NavItem = { label: 'Pesanan saya', href: '/app/jastip/pesanan', icon: 'struk' };
const FIND_JASTIP: NavItem = { label: 'Cari jastip', href: '/jastip', icon: 'keranjang' };
const REPORTS: NavItem = { label: 'Laporan', href: '/app/laporan', icon: 'laporan' };

const LEDGER: NavGroup = {
  label: 'Buku',
  items: [
    { label: 'Ringkasan buku', href: '/app/buku', icon: 'buku' },
    REPORTS,
    { label: 'Laporan keuangan', href: '/app/buku/laporan', icon: 'pembukuan' },
    { label: 'Jurnal umum', href: '/app/buku/jurnal', icon: 'struk' },
    { label: 'Neraca saldo', href: '/app/buku/neraca-saldo', icon: 'tagihan' },
  ],
};

function accountGroup(businessItem: NavItem): NavGroup {
  return {
    label: 'Akun',
    items: [
      { label: 'Pemberitahuan', href: '/app/pemberitahuan', icon: 'lonceng' },
      { label: 'Pindai kode', href: '/app/pindai', icon: 'pindai' },
      businessItem,
      { label: 'Pengaturan', href: '/app/pengaturan', icon: 'akun' },
    ],
  };
}

const BUSINESS_PROFILE: NavItem = { label: 'Profil usaha', href: '/app/usaha', icon: 'toko' };
const OPEN_BUSINESS: NavItem = { label: 'Buka usaha', href: '/app/usaha/baru', icon: 'toko' };

export const NAVIGATION: Record<Role, RoleNavigation> = {
  penitip: {
    groups: [
      {
        label: 'Ruang kerja',
        items: [HOME, TASKS, PARTNERS, DELIVERY, DROPS, COUNTS, SETTLEMENTS, DISPUTES],
      },
      {
        label: 'Kelola usaha',
        items: [
          { label: 'Produk', href: '/app/produk', icon: 'keranjang' },
          STOCK,
          PROPOSALS,
          { label: 'Cari toko', href: '/cari/toko', icon: 'lokasi' },
          DOCUMENTS,
        ],
      },
      LEDGER,
      accountGroup(BUSINESS_PROFILE),
    ],
    primary: [HOME, PARTNERS, DELIVERY, SETTLEMENTS],
  },
  toko: {
    groups: [
      {
        label: 'Ruang kerja',
        items: [HOME, TASKS, RECORD, PARTNERS, DROPS, COUNTS, SETTLEMENTS, DISPUTES],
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
      accountGroup(BUSINESS_PROFILE),
    ],
    primary: [HOME, { ...RECORD, label: 'Catat' }, PARTNERS, SETTLEMENTS],
  },
  jastiper: {
    groups: [
      { label: 'Ruang kerja', items: [HOME, TASKS, SESSIONS, SHOPPING, INCOMING, MONEY] },
      { label: 'Kelola usaha', items: [NEW_SESSION, DOCUMENTS] },
      LEDGER,
      accountGroup(BUSINESS_PROFILE),
    ],
    primary: [HOME, SESSIONS, SHOPPING, MONEY],
  },
  pemesan: {
    groups: [
      {
        label: 'Belanja',
        items: [HOME, FIND_JASTIP, ORDERS, { ...REPORTS, label: 'Pengeluaran' }, TASKS],
      },
      accountGroup(OPEN_BUSINESS),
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

function matchLength(item: NavItem, pathname: string): number {
  if (item.href === HOME.href) return pathname === HOME.href ? item.href.length : -1;
  const matches = pathname === item.href || pathname.startsWith(`${item.href}/`);
  return matches ? item.href.length : -1;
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
