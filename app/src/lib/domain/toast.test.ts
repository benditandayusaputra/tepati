import { describe, expect, it } from 'vitest';
import { durationOf, MAX_TOASTS, withoutToast, withToast, type ToastItem } from './toast';

function toastOf(id: number): ToastItem {
  return { id, tone: 'info', message: `Pesan ${id}` };
}

describe('29.9 toast spesifik dan bisa ditunda', () => {
  it('hanya tiga toast terakhir yang disimpan', () => {
    const items = [1, 2, 3, 4].reduce<ToastItem[]>((all, id) => withToast(all, toastOf(id)), []);
    expect(MAX_TOASTS).toBe(3);
    expect(items.map((item) => item.id)).toEqual([2, 3, 4]);
  });

  it('toast dihapus menurut id', () => {
    expect(withoutToast([toastOf(1), toastOf(2)], 1)).toEqual([toastOf(2)]);
  });

  it('toast tanpa aksi hilang sendiri setelah 6 detik, toast beraksi menunggu ditutup', () => {
    expect(durationOf(toastOf(1))).toBe(6000);
    expect(durationOf({ ...toastOf(2), action: { label: 'Lihat', href: '/app' } })).toBeNull();
  });
});
