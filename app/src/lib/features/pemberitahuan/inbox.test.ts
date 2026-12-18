import { describe, expect, it } from 'vitest';
import type { AppNotification } from '#lib/features/titip/records.ts';
import {
  emptyMessageOf,
  hasNewArrival,
  inboxApiPath,
  inboxHref,
  isUrgentBanner,
  olderHref,
} from './inbox';

const NOW = Date.parse('2026-12-18T03:00:00Z');

function urgent(changes: Partial<AppNotification> = {}): AppNotification {
  return {
    id: 'a',
    type: 'JASTIP_LINE_APPROVAL',
    urgency: 'URGENT',
    title: 'Strudel Apel di atas batas',
    body: '',
    link: '/app/jastip/pesanan/a',
    read_at: null,
    created_at: '2026-12-18T02:00:00Z',
    ...changes,
  };
}

describe('kotak pemberitahuan', () => {
  it('FR-NTF-04 tautan saring menghilangkan nilai bawaan', () => {
    expect(inboxHref('semua')).toBe('/app/pemberitahuan');
    expect(inboxHref('mendesak')).toBe('/app/pemberitahuan?saring=mendesak');
  });

  it('FR-NTF-04 tautan lebih lama membawa filter dan kursor', () => {
    expect(olderHref('semua', 'abc')).toBe('?cursor=abc');
    expect(olderHref('mendesak', 'abc')).toBe('?saring=mendesak&cursor=abc');
  });

  it('FR-NTF-04 hanya saring dan kursor yang diteruskan ke API', () => {
    expect(inboxApiPath(new URLSearchParams())).toBe('/notifications');
    const params = new URLSearchParams({ saring: 'belum-dibaca', cursor: 'abc', lain: 'x' });
    expect(inboxApiPath(params)).toBe('/notifications?saring=belum-dibaca&cursor=abc');
  });

  it('FR-NTF-04 pesan kosong per filter', () => {
    expect(emptyMessageOf('semua')).toBe(
      'Belum ada pemberitahuan. Kabar dari mitra dan pengingat tenggat muncul di sini.',
    );
    expect(emptyMessageOf('belum-dibaca')).toBe('Semua pemberitahuan sudah dibaca.');
    expect(emptyMessageOf('mendesak')).toBe('Tidak ada pemberitahuan mendesak.');
  });

  it('FR-NTF-10 spanduk mendesak hilang setelah dibaca atau lewat sehari', () => {
    expect(isUrgentBanner(urgent(), NOW)).toBe(true);
    expect(isUrgentBanner(urgent({ urgency: 'NORMAL' }), NOW)).toBe(false);
    expect(isUrgentBanner(urgent({ read_at: '2026-12-18T02:30:00Z' }), NOW)).toBe(false);
    expect(isUrgentBanner(urgent({ created_at: '2026-12-17T02:59:00Z' }), NOW)).toBe(false);
  });

  it('FR-NTF-02 pemberitahuan pertama sejak terhubung memuat ulang daftar', () => {
    expect(hasNewArrival(undefined, 'a')).toBe(false);
    expect(hasNewArrival(null, 'a')).toBe(true);
    expect(hasNewArrival('a', 'a')).toBe(false);
    expect(hasNewArrival('a', 'b')).toBe(true);
    expect(hasNewArrival('a', null)).toBe(false);
  });
});
