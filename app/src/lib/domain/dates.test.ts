import { describe, expect, it } from 'vitest';
import { formatDate } from './dates';

describe('NFR-13 tanggal Indonesia dengan label zona', () => {
  it('memakai tanggal di zona WIB', () => {
    expect(formatDate('2026-12-06T18:30:00Z')).toBe('7 Des 2026 WIB');
  });
});
