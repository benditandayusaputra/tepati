import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { announceToast, Toasts } from './toast.svelte.ts';

const TOAST_MS = 6000;
const SHORT_WAIT_MS = 2000;
const SAVED = { tone: 'berhasil', message: 'Hitungan disimpan.' } as const;

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe('29.9 toast spesifik dan bisa ditunda: hilang sendiri', () => {
  it('toast tanpa aksi hilang setelah 6 detik', () => {
    const toasts = new Toasts();
    toasts.show(SAVED);
    vi.advanceTimersByTime(TOAST_MS - 1);
    expect(toasts.items).toHaveLength(1);
    vi.advanceTimersByTime(1);
    expect(toasts.items).toHaveLength(0);
  });

  it('toast beraksi tidak pernah hilang sendiri', () => {
    const toasts = new Toasts();
    const id = toasts.show({ ...SAVED, action: { label: 'Lihat', href: '/app' } });
    vi.advanceTimersByTime(TOAST_MS * 10);
    expect(toasts.items.map((item) => item.id)).toEqual([id]);
    toasts.dismiss(id);
    expect(toasts.items).toHaveLength(0);
  });
});

describe('29.9 toast spesifik dan bisa ditunda: jeda', () => {
  it('jeda menahan toast dan lanjut memberi waktu penuh lagi', () => {
    const toasts = new Toasts();
    toasts.show(SAVED);
    vi.advanceTimersByTime(TOAST_MS - SHORT_WAIT_MS);
    toasts.pause();
    vi.advanceTimersByTime(TOAST_MS * 2);
    expect(toasts.items).toHaveLength(1);
    toasts.resume();
    vi.advanceTimersByTime(TOAST_MS - 1);
    expect(toasts.items).toHaveLength(1);
    vi.advanceTimersByTime(1);
    expect(toasts.items).toHaveLength(0);
  });

  it('toast baru saat dijeda menunggu sampai jeda selesai', () => {
    const toasts = new Toasts();
    toasts.pause();
    toasts.show(SAVED);
    vi.advanceTimersByTime(TOAST_MS * 2);
    expect(toasts.items).toHaveLength(1);
    toasts.resume();
    vi.advanceTimersByTime(TOAST_MS);
    expect(toasts.items).toHaveLength(0);
  });
});

describe('29.9 berhasil memunculkan toast spesifik', () => {
  it('pengumuman toast tampil selama didengarkan', () => {
    const toasts = new Toasts();
    const target = new EventTarget();
    const stop = toasts.listen(target);
    announceToast(SAVED, target);
    expect(toasts.items.map((item) => item.message)).toEqual([SAVED.message]);
    stop();
    announceToast(SAVED, target);
    expect(toasts.items).toHaveLength(1);
  });
});
