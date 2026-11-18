import { describe, expect, it } from 'vitest';
import { isServerFailure, retryToast } from './feedback';

describe('umpan balik aksi', () => {
  it('29.9 gagal server atau jaringan memakai toast Coba lagi', () => {
    expect(isServerFailure({ status: 503 })).toBe(true);
    expect(isServerFailure({ code: 'SERVICE_UNAVAILABLE' })).toBe(true);
    expect(isServerFailure({ code: 'INTERNAL' })).toBe(true);
    expect(isServerFailure({ status: 422, code: 'VALIDATION_FAILED' })).toBe(false);
    expect(isServerFailure({ code: 'VALIDATION_FAILED' })).toBe(false);
    const toast = retryToast('Layanan sedang sibuk.', () => undefined);
    expect(toast.tone).toBe('gagal');
    expect(toast.action?.label).toBe('Coba lagi');
  });
});
