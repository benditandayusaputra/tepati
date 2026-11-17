import { describe, expect, it } from 'vitest';
import { deadlineOf } from './deadline';
import type { DisputeDetail } from './types';

const base = {
  status: 'OPEN',
  is_bounded: true,
  respond_by: '2026-12-10T00:00:00Z',
  resolved_at: null,
  escalation_ends_at: null,
} as DisputeDetail;
const now = Date.parse('2026-12-09T00:00:00Z');

describe('BR-DSP-03 dan BR-DSP-05 hitung mundur sanggahan', () => {
  it('usulan berbatas berlaku bila diam', () => {
    expect(deadlineOf(base, now)).toContain('Usulan terakhir berlaku dalam');
  });

  it('usulan berjenis nilai naik ke Butuh penyelesaian', () => {
    expect(deadlineOf({ ...base, is_bounded: false }, now)).toContain('Naik ke Butuh penyelesaian');
  });

  it('eskalasi menghitung 14 hari sampai catatan asli berlaku', () => {
    const escalated = { ...base, status: 'ESCALATED', escalation_ends_at: '2026-12-20T00:00:00Z' };
    expect(deadlineOf(escalated, now)).toContain('Catatan asli berlaku');
  });
});
