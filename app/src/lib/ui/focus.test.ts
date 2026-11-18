import { describe, expect, it, vi } from 'vitest';
import { focusFirstInvalid } from './focus';

describe('fokus setelah gagal validasi', () => {
  it('29.9 fokus ke isian pertama yang salah', async () => {
    const focus = vi.fn();
    const querySelector = vi.fn(() => ({ focus }));
    await focusFirstInvalid({ querySelector } as unknown as ParentNode);
    expect(querySelector).toHaveBeenCalledWith('[aria-invalid="true"]');
    expect(focus).toHaveBeenCalledOnce();
  });
});
