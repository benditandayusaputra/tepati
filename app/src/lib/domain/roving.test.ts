import { describe, expect, it } from 'vitest';
import { rovingIndex } from './roving';

describe('NFR-12 tab bisa dipakai dengan papan ketik', () => {
  it.each([
    { current: 0, key: 'ArrowRight', expected: 1 },
    { current: 2, key: 'ArrowRight', expected: 0 },
    { current: 1, key: 'ArrowLeft', expected: 0 },
    { current: 0, key: 'ArrowLeft', expected: 2 },
    { current: 1, key: 'Home', expected: 0 },
    { current: 0, key: 'End', expected: 2 },
  ])('$key dari tab $current menuju tab $expected', ({ current, key, expected }) => {
    expect(rovingIndex(current, key, 3)).toBe(expected);
  });

  it('tombol lain tidak memindahkan tab', () => {
    expect(rovingIndex(1, 'Enter', 3)).toBeNull();
    expect(rovingIndex(1, 'constructor', 3)).toBeNull();
  });
});
