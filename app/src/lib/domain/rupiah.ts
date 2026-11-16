const THOUSANDS_BOUNDARY = /\B(?=(\d{3})+(?!\d))/g;

export function formatThousands(amount: number): string {
  return Math.trunc(amount).toString().replace(THOUSANDS_BOUNDARY, '.');
}

export function formatRupiah(amount: number): string {
  const sign = amount < 0 ? '-' : '';
  return `${sign}Rp${formatThousands(Math.abs(amount))}`;
}

export function parseRupiahInput(text: string): number | null {
  const digits = text.replace(/\D/g, '');
  if (digits === '') return null;
  const amount = Number(digits);
  return Number.isSafeInteger(amount) ? amount : null;
}
