import { describe, expect, it } from 'vitest';
import { formatRupiah, formatThousands, parseRupiahInput } from './rupiah';

describe('NFR-13 rupiah tanpa desimal', () => {
  it.each([
    [0, 'Rp0'],
    [1750, 'Rp1.750'],
    [53750, 'Rp53.750'],
    [1080000, 'Rp1.080.000'],
    [-135000, '-Rp135.000'],
  ])('%i ditulis %s', (amount, text) => {
    expect(formatRupiah(amount)).toBe(text);
  });

  it('pemisah ribuan memakai titik', () => {
    expect(formatThousands(290400)).toBe('290.400');
  });

  it.each([
    ['Rp53.750', 53750],
    ['53 750', 53750],
    ['', null],
    ['abc', null],
    ['99999999999999999999', null],
  ])('isian %s dibaca %s', (text, amount) => {
    expect(parseRupiahInput(text)).toBe(amount);
  });
});
