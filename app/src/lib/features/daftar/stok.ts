import { formatLocalDate } from '#lib/domain/dates.ts';
import type { BatchStatus, MovementLine, ProductStock } from '#lib/domain/stok.ts';
import type { CellTone, TableColumn, TableRow } from '#lib/domain/tabel.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import type {
  AgreementLine,
  Batch,
  Holding,
  PartnershipDetail,
  PartnershipSummary,
} from '#lib/features/titip/types.ts';
import { toneOn } from '#lib/ui/cell-tone.ts';
import { choiceField, partnerField, searchField } from './fields';
import { businessEmpty } from './kosong';
import { MOVEMENT_TYPE, STOCK_STATUS } from './labels';
import type { FilterField, ListView } from './types';

export const STOCK_FILTERS = ['q', 'mitra', 'tanda'] as const;

const STATUS_TONES: Record<BatchStatus, CellTone> = {
  SAFE: 'aman',
  NEAR_EXPIRY: 'peringatan',
  EXPIRED: 'bahaya',
};
const NO_DATE = 'Tanpa tanggal';
const SOURCE_PATHS: Record<string, string> = {
  DROP: '/app/titipan',
  COUNT: '/app/hitung',
  CORRECTION: '/app/sanggahan',
};

const EXPIRY_COLUMN: TableColumn = { key: 'kedaluwarsa', label: 'Kedaluwarsa terdekat' };
const STATUS_COLUMN: TableColumn = { key: 'tanda', label: 'Tanda' };

function expiryText(date: string | null): string {
  return date ? formatLocalDate(date) : NO_DATE;
}

function statusCells(nearestExpiry: string | null, status: BatchStatus): Record<string, string> {
  return { kedaluwarsa: expiryText(nearestExpiry), tanda: STOCK_STATUS[status] ?? status };
}

export const PRODUCT_STOCK_VIEW: ListView<ProductStock> = {
  caption: 'Stok per produk',
  noun: 'produk',
  thumbnailIcon: 'kotak',
  columns: [
    { key: 'produk', label: 'Produk' },
    { key: 'mitra', label: 'Mitra', isNumeric: true },
    { key: 'sisa', label: 'Sisa', isNumeric: true },
    EXPIRY_COLUMN,
    STATUS_COLUMN,
  ],
  rowOf: (stock) => ({
    key: stock.product_id,
    imageFileID: stock.photo_file_id,
    cells: {
      produk: stock.product_name,
      mitra: `${stock.partners} mitra`,
      sisa: `${stock.units} ${stock.unit}`,
      ...statusCells(stock.nearest_expiry, stock.status),
    },
    sortValues: { mitra: stock.partners, sisa: stock.units },
    tones: toneOn('tanda', STATUS_TONES[stock.status]),
  }),
};

export const PARTNER_STOCK_VIEW: ListView<Holding> = {
  caption: 'Stok per mitra',
  noun: 'baris',
  thumbnailIcon: 'kotak',
  columns: [
    { key: 'produk', label: 'Produk' },
    { key: 'mitra', label: 'Mitra' },
    { key: 'sisa', label: 'Sisa', isNumeric: true },
    EXPIRY_COLUMN,
    STATUS_COLUMN,
  ],
  rowOf: (holding) => ({
    key: `${holding.partnership_id}|${holding.product_id}`,
    imageFileID: holding.photo_file_id,
    href: `/app/stok/${holding.partnership_id}/${holding.product_id}`,
    cells: {
      produk: holding.product_name,
      mitra: holding.partner_name,
      sisa: `${holding.units} ${holding.unit}`,
      ...statusCells(holding.nearest_expiry, holding.status),
    },
    sortValues: { sisa: holding.units },
    tones: toneOn('tanda', STATUS_TONES[holding.status]),
  }),
};

function batchCells(batch: Batch): Record<string, string> {
  return {
    titipan: batch.drop_number,
    kedaluwarsa: expiryText(batch.expiry_date),
    umur: `${batch.age_days} hari`,
    sisa: `${batch.remaining} ${batch.unit}`,
    tanda: STOCK_STATUS[batch.status] ?? batch.status,
  };
}

const BATCH_COLUMNS: TableColumn[] = [
  { key: 'titipan', label: 'Titipan' },
  { key: 'kedaluwarsa', label: 'Kedaluwarsa' },
  { key: 'umur', label: 'Umur', isNumeric: true },
  { key: 'sisa', label: 'Sisa', isNumeric: true },
  STATUS_COLUMN,
];

function batchRow(batch: Batch): TableRow {
  return {
    key: batch.id,
    cells: { produk: batch.product_name, ...batchCells(batch) },
    sortValues: { umur: batch.age_days, sisa: batch.remaining },
    tones: toneOn('tanda', STATUS_TONES[batch.status]),
  };
}

export function batchView(partnershipID: string): ListView<Batch> {
  return {
    caption: 'Stok per batch',
    noun: 'batch',
    columns: [{ key: 'produk', label: 'Produk' }, ...BATCH_COLUMNS],
    rowOf: (batch) => ({
      ...batchRow(batch),
      href: `/app/stok/${partnershipID}/${batch.product_id}`,
    }),
  };
}

export const SHELF_BATCH_VIEW: ListView<Batch> = {
  caption: 'Batch di rak',
  noun: 'batch',
  columns: BATCH_COLUMNS,
  rowOf: (batch) => ({ ...batchRow(batch), href: `/app/titipan/${batch.drop_id}` }),
};

function signed(qty: number): string {
  return qty > 0 ? `+${qty}` : String(qty);
}

export function sourceHref(line: MovementLine): string | undefined {
  const path = SOURCE_PATHS[line.source_type];
  return path ? `${path}/${line.source_id}` : undefined;
}

export function movementView(timezone: string): ListView<MovementLine> {
  return {
    caption: 'Riwayat mutasi',
    noun: 'mutasi',
    columns: [
      { key: 'sumber', label: 'Sumber' },
      { key: 'tanggal', label: 'Tanggal' },
      { key: 'mutasi', label: 'Mutasi' },
      { key: 'jumlah', label: 'Jumlah', isNumeric: true },
      { key: 'saldo', label: 'Saldo', isNumeric: true },
    ],
    rowOf: (line) => ({
      key: `${line.type}|${line.source_type}|${line.source_id}`,
      href: sourceHref(line),
      cells: {
        sumber: line.source_number,
        tanggal: formatDateTimeInZone(line.occurred_at, timezone),
        mutasi: MOVEMENT_TYPE[line.type] ?? line.type,
        jumlah: signed(line.qty),
        saldo: String(line.balance),
      },
      sortValues: { tanggal: line.occurred_at, jumlah: line.qty, saldo: line.balance },
    }),
  };
}

export function agreementProductOf(
  detail: PartnershipDetail,
  productID: string,
): AgreementLine | undefined {
  return detail.agreements
    .flatMap((agreement) => agreement.lines)
    .find((line) => line.product_id === productID);
}

export function stockFields(partnerships: PartnershipSummary[]): FilterField[] {
  return [
    searchField('Cari produk atau mitra'),
    partnerField(partnerships),
    choiceField({
      name: 'tanda',
      label: 'Tanda',
      placeholder: 'Semua tanda',
      labels: STOCK_STATUS,
    }),
  ];
}

export const STOCK_EMPTY = businessEmpty({
  penitip: {
    message: 'Belum ada stok titipan.',
    illustration: 'IL-05',
    action: { label: 'Antar barang', href: '/app/antar' },
  },
  toko: {
    message: 'Belum ada stok titipan.',
    illustration: 'IL-05',
    action: { label: 'Catat titipan masuk', href: '/app/catat' },
  },
});
