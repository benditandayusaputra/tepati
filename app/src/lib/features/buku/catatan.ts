import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import { CONSIGNED_COLUMNS, FIXED_ASSET_LABELS } from './labels-laporan';
import type { ReportRow } from './types';
import type { AssetCostRow, Notes } from './types-laporan';

export const CONSIGNED_TABLE: TableColumn[] = [
  { key: 'penitip', label: CONSIGNED_COLUMNS.consignor },
  { key: 'unit', label: CONSIGNED_COLUMNS.units, isNumeric: true },
  { key: 'nilai', label: CONSIGNED_COLUMNS.value, isNumeric: true },
];

export function consignedRows(notes: Notes): TableRow[] {
  return notes.consigned.map((row) => ({
    key: row.consignor_name,
    cells: {
      penitip: row.consignor_name,
      unit: formatThousands(row.units),
      nilai: formatRupiah(row.retail_value),
    },
    sortValues: { unit: row.units, nilai: row.retail_value },
  }));
}

export function inventoryRows(notes: Notes): ReportRow[] {
  return notes.inventory.map((row) => ({
    code: `${row.code}-${row.location}`,
    name: row.location ? `${row.name}, ${row.location}` : row.name,
    amount: row.amount,
  }));
}

export function assetCostRows(row: AssetCostRow): ReportRow[] {
  return [
    { code: 'awal', name: FIXED_ASSET_LABELS.opening, amount: row.opening },
    { code: 'tambah', name: FIXED_ASSET_LABELS.additions, amount: row.additions },
    { code: 'kurang', name: FIXED_ASSET_LABELS.disposals, amount: row.disposals },
  ];
}

export function depositRows(notes: Notes): ReportRow[] {
  return notes.deposits.map((row) => ({
    code: row.code,
    name: [row.code, row.title].filter(Boolean).join(' '),
    amount: row.amount,
  }));
}
