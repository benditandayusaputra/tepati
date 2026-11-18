import { formatLocalDate, formatLocalMonth } from '#lib/domain/dates.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import type { Kpi } from '#lib/features/dasbor/types.ts';
import { TAX_STATUS } from './labels-laporan';
import { permilLabel } from './period';
import type { TaxMonth, TaxYear } from './types-laporan';

export const TAX_COLUMNS: TableColumn[] = [
  { key: 'masa', label: 'Masa' },
  { key: 'peredaran', label: 'Peredaran bruto', isNumeric: true },
  { key: 'kumulatif', label: 'Kumulatif sebelumnya', isNumeric: true },
  { key: 'dasar', label: 'Dasar pengenaan', isNumeric: true },
  { key: 'pph', label: 'PPh final', isNumeric: true },
  { key: 'status', label: 'Status' },
];

export function taxStatusLabel(month: TaxMonth): string {
  if (month.status !== 'PAID') return TAX_STATUS[month.status];
  return TAX_STATUS.PAID.replace('{date}', formatLocalDate(month.paid_on ?? month.due_on)).replace(
    '{ntpn}',
    month.ntpn,
  );
}

export function taxRows(year: TaxYear): TableRow[] {
  return year.months.map((month) => ({
    key: month.month,
    cells: {
      masa: formatLocalMonth(month.month),
      peredaran: formatRupiah(month.revenue),
      kumulatif: formatRupiah(month.cumulative_before),
      dasar: formatRupiah(month.taxable_base),
      pph: formatRupiah(month.tax),
      status: taxStatusLabel(month),
    },
    sortValues: {
      masa: month.month,
      peredaran: month.revenue,
      kumulatif: month.cumulative_before,
      dasar: month.taxable_base,
      pph: month.tax,
    },
  }));
}

export function dueMonths(year: TaxYear): TaxMonth[] {
  return year.months.filter(
    (month) => month.status === 'RECORDED' || month.status === 'UNRECORDED',
  );
}

export function isOverdue(month: TaxMonth, today: string): boolean {
  return today > month.due_on;
}

export function limitMessage(year: TaxYear): string {
  const limit = formatRupiah(year.limit_amount);
  if (year.limit === 'OVER_LIMIT') {
    return `Peredaran bruto tahun ini sudah melewati ${limit}. Bicarakan dengan petugas pajak.`;
  }
  if (year.limit === 'NEAR_LIMIT') {
    return `Peredaran bruto tahun ini sudah ${permilLabel(year.limit_permil)} dari batas ${limit}.`;
  }
  return '';
}

export function taxKpis(year: TaxYear): Kpi[] {
  const hasUnpaid = year.unpaid_tax > 0;
  return [
    {
      key: 'peredaran',
      label: `Peredaran bruto ${year.year}`,
      value: formatRupiah(year.cumulative_revenue),
      caption: 'Dari akun pendapatan usaha',
      tone: 'umum',
    },
    {
      key: 'pph',
      label: `PPh final ${year.year}`,
      value: formatRupiah(year.total_tax),
      caption: 'Masa yang sudah berakhir',
      tone: 'umum',
    },
    {
      key: 'belum',
      label: 'Belum disetor',
      value: formatRupiah(year.unpaid_tax),
      caption: hasUnpaid ? 'Catat setor setelah membayar' : 'Semua sudah disetor',
      tone: hasUnpaid ? 'peringatan' : 'umum',
    },
  ];
}
