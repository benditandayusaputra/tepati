import { describe, expect, it } from 'vitest';
import { pendingByPartnership, withUploadedPhotos, type OutboxEntry } from './order';

function entry(id: string, partnershipID: string, status: OutboxEntry['status']): OutboxEntry {
  return {
    id,
    partnershipID,
    status,
    recordedAt: RECORDED[id] ?? '',
    label: id,
    path: '/drops',
    body: {},
    linkPrefix: '/app/titipan/',
    error: '',
    sentAt: null,
    link: null,
  };
}

const RECORDED: Record<string, string> = {
  a: '2026-12-01T01:00:00Z',
  b: '2026-12-01T02:00:00Z',
  c: '2026-12-01T03:00:00Z',
  lama: '2026-12-01T01:00:00Z',
  baru: '2026-12-01T02:00:00Z',
};

describe('BR-PWA-04 antrean berurutan per kemitraan', () => {
  it('catatan yang ditolak hanya menahan catatan berikutnya di kemitraan yang sama', () => {
    const entries = [
      entry('b', 'mitra-1', 'WAITING'),
      entry('a', 'mitra-1', 'FAILED'),
      entry('c', 'mitra-2', 'WAITING'),
    ];
    expect(pendingByPartnership(entries).map((item) => item.id)).toEqual(['c']);
  });

  it('mengirim dari yang paling lama dicatat', () => {
    const entries = [entry('baru', 'mitra-1', 'WAITING'), entry('lama', 'mitra-1', 'WAITING')];
    expect(pendingByPartnership(entries).map((item) => item.id)).toEqual(['lama', 'baru']);
  });
});

describe('FR-PWA-06 foto luring', () => {
  it('menambahkan berkas yang baru diunggah ke foto yang sudah ada', () => {
    const body = withUploadedPhotos({ photo_file_ids: ['lama'], lines: [] }, ['baru']);
    expect(body).toEqual({ photo_file_ids: ['lama', 'baru'], lines: [] });
  });

  it('membuat daftar foto bila isian belum punya', () => {
    expect(withUploadedPhotos({}, ['satu'])).toEqual({ photo_file_ids: ['satu'] });
  });
});
