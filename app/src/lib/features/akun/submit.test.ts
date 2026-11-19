import { describe, expect, it, vi } from 'vitest';
import type { Toasts } from '#lib/ui/toast.svelte.ts';
import { submitWithFeedback } from './submit';

function setup(prepare: () => Promise<string>) {
  const toasts = { show: vi.fn() } as unknown as Toasts;
  const onSaved = vi.fn();
  const onBusy = vi.fn();
  const submit = submitWithFeedback({
    toasts,
    success: 'Profil disimpan.',
    reset: false,
    onBusy,
    onSaved,
    prepare,
  });
  const cancel = vi.fn();
  const input = { formData: new FormData(), cancel } as unknown as Parameters<typeof submit>[0];
  return { submit, input, toasts, onSaved, onBusy, cancel };
}

describe('simpan dengan mode edit', () => {
  it('FR-AUTH-07 unggahan gagal membatalkan simpan dan memberi tahu pengguna', async () => {
    const { submit, input, toasts, cancel, onBusy } = setup(() => Promise.resolve('Berkas rusak.'));
    expect(await submit(input)).toBeUndefined();
    expect(cancel).toHaveBeenCalled();
    expect(onBusy).toHaveBeenLastCalledWith(false);
    expect(toasts.show).toHaveBeenCalledWith({ tone: 'gagal', message: 'Berkas rusak.' });
  });

  it('FR-AUTH-07 simpan berhasil menutup mode edit dan menampilkan toast', async () => {
    const { submit, input, toasts, onSaved, cancel } = setup(() => Promise.resolve(''));
    const after = await submit(input);
    expect(cancel).not.toHaveBeenCalled();
    if (typeof after !== 'function') throw new Error('want result handler');
    await after({
      result: { type: 'success', status: 200, location: '/app/pengaturan' },
      update: () => Promise.resolve(),
      formElement: {},
    } as unknown as Parameters<typeof after>[0]);
    expect(onSaved).toHaveBeenCalled();
    expect(toasts.show).toHaveBeenCalledWith({ tone: 'berhasil', message: 'Profil disimpan.' });
  });
});
