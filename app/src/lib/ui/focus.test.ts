import { describe, expect, it, vi } from 'vitest';
import { focusFirstInvalid, syncScrollFocus } from './focus';

describe('fokus setelah gagal validasi', () => {
  it('29.9 fokus ke isian pertama yang salah', async () => {
    const focus = vi.fn();
    const querySelector = vi.fn(() => ({ focus }));
    await focusFirstInvalid({ querySelector } as unknown as ParentNode);
    expect(querySelector).toHaveBeenCalledWith('[aria-invalid="true"]');
    expect(focus).toHaveBeenCalledOnce();
  });
});

describe('wadah tabel yang bisa digulir', () => {
  function wadah(scrollWidth: number, clientWidth: number) {
    return { scrollWidth, clientWidth, tabIndex: -1, removeAttribute: vi.fn() };
  }

  it('NFR-12 tabel yang melebihi layar bisa dicapai dengan papan ketik', () => {
    const element = wadah(340, 296);
    syncScrollFocus(element);
    expect(element.tabIndex).toBe(0);
    expect(element.removeAttribute).not.toHaveBeenCalled();
  });

  it('NFR-12 tabel yang muat di layar tidak menambah perhentian Tab', () => {
    const element = wadah(296, 296);
    syncScrollFocus(element);
    expect(element.tabIndex).toBe(-1);
    expect(element.removeAttribute).toHaveBeenCalledWith('tabindex');
  });
});
