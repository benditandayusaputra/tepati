import { formatLocalDate, formatLocalMonth } from '#lib/domain/dates.ts';
import type { ChartPoint } from '#lib/domain/grafik.ts';
import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import type { IconName } from '#lib/ui/ikon.ts';
import type { Advice, Kpi } from '#lib/features/dasbor/types.ts';
import type { Book } from './types';
import type { BookSummary, MonthRevenue, TaxDue } from './types-laporan';

type Role = Book['role'];

const ALL_ROLES: Role[] = ['CONSIGNOR', 'STORE', 'JASTIPER'];
const CONSIGNOR_ONLY: Role[] = ['CONSIGNOR'];
const MONTH_TICK_LENGTH = 3;
const YEAR_LENGTH = 4;

const PAYABLES_CAPTION: Record<Role, string> = {
  CONSIGNOR: 'Utang usaha dan lainnya',
  STORE: 'Termasuk utang kepada penitip',
  JASTIPER: 'Termasuk titipan dana pemesan',
};

export function summarySentence(summary: BookSummary): string {
  if (summary.revenue === 0) {
    return 'Belum ada pendapatan bulan ini. Jurnal terisi sendiri dari catatan Tepati.';
  }
  const result =
    summary.net_profit < 0
      ? `rugi ${formatRupiah(-summary.net_profit)}`
      : `laba bersih ${formatRupiah(summary.net_profit)}`;
  return `Bulan ini pendapatan ${formatRupiah(summary.revenue)} dan ${result}.`;
}

export function summaryKpis(summary: BookSummary, role: Role): Kpi[] {
  const isLoss = summary.net_profit < 0;
  return [
    {
      ...money('kas', 'Kas dan bank', summary.cash),
      caption: `Per ${formatLocalDate(summary.period.to)}`,
    },
    {
      ...money('pendapatan', 'Pendapatan bulan ini', summary.revenue),
      caption: 'Dari akun pendapatan usaha',
    },
    {
      ...money('laba', 'Laba bersih bulan ini', summary.net_profit),
      caption: isLoss ? 'Rugi' : 'Dari jurnal bulan ini',
      tone: isLoss ? 'bahaya' : 'umum',
    },
    {
      ...money('piutang', 'Piutang', summary.receivables),
      caption: 'Saldo semua akun piutang di buku',
    },
    { ...money('utang', 'Utang', summary.payables), caption: PAYABLES_CAPTION[role] },
    {
      key: 'jurnal',
      label: 'Jurnal bulan ini',
      value: formatThousands(summary.entry_count),
      caption: 'Otomatis dan manual',
      tone: 'umum',
    },
  ];
}

function money(key: string, label: string, amount: number): Kpi {
  return { key, label, value: formatRupiah(amount), caption: '', tone: 'umum' };
}

export function monthPoints(months: MonthRevenue[]): ChartPoint[] {
  return months.map((month) => {
    const label = formatLocalMonth(month.month);
    return {
      key: month.month,
      label,
      tick: label.slice(0, MONTH_TICK_LENGTH),
      value: month.revenue,
      valueLabel: formatRupiah(month.revenue),
    };
  });
}

export function taxAdvice(taxDue: TaxDue): Advice {
  const amount = formatRupiah(taxDue.amount);
  const due = formatLocalDate(taxDue.due_on);
  return {
    title: `Setor PPh final ${formatLocalMonth(taxDue.month)}`,
    body: taxDue.is_overdue
      ? `Perkiraan ${amount} sudah lewat jatuh tempo ${due}.`
      : `Perkiraan ${amount}, jatuh tempo ${due}.`,
    actionLabel: 'Catat setor',
    href: `/app/buku/pajak?tahun=${taxDue.month.slice(0, YEAR_LENGTH)}`,
    levelLabel: 'Perlu dilihat',
    level: 'MEDIUM',
  };
}

export interface MenuLink {
  href: string;
  label: string;
  hint: string;
  icon: IconName;
  roles: Role[];
}

export interface MenuSection {
  key: string;
  title: string;
  links: MenuLink[];
}

const MENU: MenuSection[] = [
  {
    key: 'catat',
    title: 'Catat',
    links: [
      {
        href: '/app/buku/catat',
        label: 'Catat transaksi',
        hint: 'Uang masuk, keluar, modal, prive',
        icon: 'catat',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/jurnal/baru',
        label: 'Jurnal manual',
        hint: 'Untuk yang paham debit dan kredit',
        icon: 'tambah',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/saldo-awal',
        label: 'Saldo awal',
        hint: 'Saldo saat mulai memakai Tepati',
        icon: 'dompet',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/bahan',
        label: 'Bahan',
        hint: 'Stok dan pembelian bahan',
        icon: 'keranjang',
        roles: CONSIGNOR_ONLY,
      },
      {
        href: '/app/buku/produksi',
        label: 'Resep dan produksi',
        hint: 'HPP per unit dari resep',
        icon: 'hitung-sisa',
        roles: CONSIGNOR_ONLY,
      },
      {
        href: '/app/buku/aset',
        label: 'Aset tetap',
        hint: 'Jadwal penyusutan dan pelepasan',
        icon: 'kotak',
        roles: ALL_ROLES,
      },
    ],
  },
  {
    key: 'laporan',
    title: 'Laporan',
    links: [
      {
        href: '/app/buku/laporan',
        label: 'Laporan keuangan',
        hint: 'Laba rugi, posisi, arus kas, catatan',
        icon: 'laporan',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/jurnal',
        label: 'Jurnal umum',
        hint: 'Semua jurnal per periode',
        icon: 'buku',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/buku-besar',
        label: 'Buku besar',
        hint: 'Mutasi per akun',
        icon: 'pembukuan',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/neraca-saldo',
        label: 'Neraca saldo',
        hint: 'Saldo semua akun',
        icon: 'struk',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/umur',
        label: 'Umur piutang dan utang',
        hint: 'Siapa yang belum bayar dan sejak kapan',
        icon: 'jam',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/mitra',
        label: 'Laba per toko',
        hint: 'Untung per toko mitra',
        icon: 'grafik',
        roles: CONSIGNOR_ONLY,
      },
    ],
  },
  {
    key: 'kelola',
    title: 'Kelola',
    links: [
      {
        href: '/app/buku/akun',
        label: 'Bagan akun',
        hint: 'Subakun dan nama tampilan',
        icon: 'pengaturan',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/tutup',
        label: 'Tutup buku',
        hint: 'Kunci bulan yang sudah selesai',
        icon: 'segel',
        roles: ALL_ROLES,
      },
      {
        href: '/app/buku/pajak',
        label: 'PPh final',
        hint: 'Perkiraan dan catatan setor',
        icon: 'tagihan',
        roles: ALL_ROLES,
      },
    ],
  },
];

export function menuSections(role: Role): MenuSection[] {
  return MENU.map((section) => ({
    ...section,
    links: section.links.filter((item) => item.roles.includes(role)),
  }));
}
