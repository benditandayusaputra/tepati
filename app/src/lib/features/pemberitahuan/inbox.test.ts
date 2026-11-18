import { describe, expect, it } from 'vitest';
import { emptyMessageOf, hasNewArrival, inboxApiPath, inboxHref, olderHref } from './inbox';

describe('kotak pemberitahuan', () => {
  it('FR-NTF-04 tautan saring menghilangkan nilai bawaan', () => {
    expect(inboxHref('semua')).toBe('/app/pemberitahuan');
    expect(inboxHref('mendesak')).toBe('/app/pemberitahuan?saring=mendesak');
  });

  it('FR-NTF-04 tautan lebih lama membawa saringan dan kursor', () => {
    expect(olderHref('semua', 'abc')).toBe('?cursor=abc');
    expect(olderHref('mendesak', 'abc')).toBe('?saring=mendesak&cursor=abc');
  });

  it('FR-NTF-04 hanya saring dan kursor yang diteruskan ke API', () => {
    expect(inboxApiPath(new URLSearchParams())).toBe('/notifications');
    const params = new URLSearchParams({ saring: 'belum-dibaca', cursor: 'abc', lain: 'x' });
    expect(inboxApiPath(params)).toBe('/notifications?saring=belum-dibaca&cursor=abc');
  });

  it('FR-NTF-04 pesan kosong per saringan', () => {
    expect(emptyMessageOf('semua')).toBe(
      'Belum ada pemberitahuan. Kabar dari mitra dan pengingat tenggat muncul di sini.',
    );
    expect(emptyMessageOf('belum-dibaca')).toBe('Semua pemberitahuan sudah dibaca.');
    expect(emptyMessageOf('mendesak')).toBe('Tidak ada pemberitahuan mendesak.');
  });

  it('FR-NTF-02 pemberitahuan pertama sejak terhubung memuat ulang daftar', () => {
    expect(hasNewArrival(undefined, 'a')).toBe(false);
    expect(hasNewArrival(null, 'a')).toBe(true);
    expect(hasNewArrival('a', 'a')).toBe(false);
    expect(hasNewArrival('a', 'b')).toBe(true);
    expect(hasNewArrival('a', null)).toBe(false);
  });
});
