import { describe, expect, it } from 'vitest';
import { toLocalWhatsApp } from './phone';

describe('nomor WhatsApp tampil lokal', () => {
  it('FR-AUTH-07 nomor 62 tampil sebagai 08', () => {
    expect(toLocalWhatsApp('6281234567891')).toBe('081234567891');
  });

  it('FR-AUTH-07 nomor kosong tetap kosong', () => {
    expect(toLocalWhatsApp('')).toBe('');
  });
});
