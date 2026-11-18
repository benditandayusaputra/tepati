import { describe, expect, it, vi } from 'vitest';
import { Confirmation } from './konfirmasi.svelte.ts';

const REMOVE = { title: 'Hapus alamat Rumah?', message: 'Alamat hilang.', confirmLabel: 'Hapus' };

describe('29.9 aksi tak bisa dibatalkan meminta konfirmasi', () => {
  it('janji terpenuhi benar saat pengguna menyetujui', async () => {
    const confirmation = new Confirmation();
    const answer = confirmation.ask(REMOVE);
    expect(confirmation.current).toEqual({ ...REMOVE, cancelLabel: 'Batal', tone: 'bahaya' });
    confirmation.answer(true);
    await expect(answer).resolves.toBe(true);
    expect(confirmation.current).toBeNull();
  });

  it('janji terpenuhi salah saat pengguna membatalkan', async () => {
    const confirmation = new Confirmation();
    const answer = confirmation.ask({ ...REMOVE, cancelLabel: 'Kembali', tone: 'biasa' });
    expect(confirmation.current?.cancelLabel).toBe('Kembali');
    confirmation.answer(false);
    await expect(answer).resolves.toBe(false);
  });

  it('pertanyaan baru membatalkan pertanyaan yang masih terbuka', async () => {
    const confirmation = new Confirmation();
    const first = confirmation.ask(REMOVE);
    const second = confirmation.ask({ ...REMOVE, title: 'Keluar dari akun?' });
    await expect(first).resolves.toBe(false);
    expect(confirmation.current?.title).toBe('Keluar dari akun?');
    confirmation.answer(true);
    await expect(second).resolves.toBe(true);
  });
});

describe('29.9 aksi tak bisa dibatalkan hanya berjalan setelah disetujui', () => {
  it('tugas berjalan setelah disetujui dan tidak berjalan setelah dibatalkan', async () => {
    const confirmation = new Confirmation();
    const task = vi.fn();
    const approved = confirmation.runAfterConfirm(REMOVE, task);
    confirmation.answer(true);
    await approved;
    const cancelled = confirmation.runAfterConfirm(REMOVE, task);
    confirmation.answer(false);
    await cancelled;
    expect(task).toHaveBeenCalledTimes(1);
  });
});
