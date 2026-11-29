export interface AmountRow {
  label: string;
  amount: string;
}

const AMOUNT_LINE = /^(.+): (-?Rp[\d.]+)$/;
const TOTAL_PREFIXES = ['Jumlah ', 'Laba '];

export function amountRowsOf(paragraphs: string[]): AmountRow[] | null {
  const rows = paragraphs.map((paragraph) => AMOUNT_LINE.exec(paragraph));
  if (rows.length === 0 || rows.some((row) => row === null)) return null;
  return rows.map((row) => ({ label: row?.[1] ?? '', amount: row?.[2] ?? '' }));
}

export function isTotalRow(row: AmountRow): boolean {
  return TOTAL_PREFIXES.some((prefix) => row.label.startsWith(prefix));
}
