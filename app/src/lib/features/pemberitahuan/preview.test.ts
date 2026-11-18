import { describe, expect, it } from 'vitest';
import type { AppNotification } from '#lib/features/titip/records.ts';
import type { InboxPage } from './inbox.ts';
import { notificationIconOf, previewOf, relativeTimeOf } from './preview.ts';

const NOW = Date.parse('2026-11-19T10:00:00Z');

function notificationOf(id: string): AppNotification {
  return {
    id,
    type: 'DROP_RECORDED',
    urgency: 'NORMAL',
    title: `Titipan ${id}`,
    body: '',
    link: '/app/titipan',
    read_at: null,
    created_at: '2026-11-19T09:00:00Z',
  };
}

describe('FR-NTF-01 pratinjau lonceng', () => {
  it('hanya lima pemberitahuan terbaru dan jumlah belum dibaca yang dipratinjau', () => {
    const items = ['1', '2', '3', '4', '5', '6'].map(notificationOf);
    const inbox: InboxPage = {
      items,
      unread: 6,
      filter: 'semua',
      next_cursor: '',
      has_more: false,
    };
    const preview = previewOf(inbox);
    expect(preview.items.map((item) => item.id)).toEqual(['1', '2', '3', '4', '5']);
    expect(preview.unread).toBe(6);
  });

  it('kotak yang gagal dimuat menjadi pratinjau kosong', () => {
    expect(previewOf(null)).toEqual({ items: [], unread: 0 });
  });

  it('ikon mengikuti jenis pemberitahuan dengan lonceng sebagai bawaan', () => {
    expect(notificationIconOf('DROP_RECORDED')).toBe('kotak');
    expect(notificationIconOf('JASTIP_BILL_ISSUED')).toBe('tas');
    expect(notificationIconOf('PUSH_TEST')).toBe('lonceng');
  });
});

describe('FR-NTF-01 waktu relatif pratinjau', () => {
  it.each([
    ['2026-11-19T09:59:30Z', 'Baru saja'],
    ['2026-11-19T09:45:00Z', '15 menit lalu'],
    ['2026-11-19T07:00:00Z', '3 jam lalu'],
    ['2026-11-17T10:00:00Z', '2 hari lalu'],
    ['2026-11-20T10:00:00Z', 'Baru saja'],
  ])('%s menjadi %s', (iso, expected) => {
    expect(relativeTimeOf(iso, NOW)).toBe(expected);
  });

  it('lebih dari seminggu memakai tanggal', () => {
    expect(relativeTimeOf('2026-11-01T10:00:00Z', NOW)).toContain('Nov 2026 WIB');
  });
});
