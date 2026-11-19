import { describe, expect, it, vi } from 'vitest';
import { ImageDraft, MAX_ORG_PHOTOS, PhotoDraft } from './draft.svelte';

vi.mock('./image', () => ({ prepareImage: (file: Blob) => Promise.resolve(file) }));
vi.mock('./upload', () => ({
  uploadImage: vi.fn(() => Promise.resolve({ ok: true, value: { id: 'f-baru' } })),
}));

const image = () => new Blob(['x'], { type: 'image/jpeg' });

describe('pratinjau gambar tunggal', () => {
  it('FR-ORG-01 gambar terpilih tampil sebelum disimpan dan hilang saat batal', () => {
    const draft = new ImageDraft('ORG_LOGO');
    expect(draft.sourceFor('f-lama')).toBe('/api/files/f-lama');
    draft.choose(image());
    expect(draft.sourceFor('f-lama')).toMatch(/^blob:/);
    draft.reset();
    expect(draft.sourceFor('f-lama')).toBe('/api/files/f-lama');
  });

  it('FR-AUTH-07 hapus foto profil terkirim saat simpan', async () => {
    const draft = new ImageDraft('AVATAR');
    draft.remove();
    const form = new FormData();
    expect(await draft.attach(form, 'avatar_file_id')).toBe('');
    expect(draft.sourceFor('f-lama')).toBeNull();
    expect(form.get('remove_avatar_file_id')).toBe('true');
    expect(form.get('avatar_file_id')).toBeNull();
  });

  it('FR-ORG-01 gambar terpilih diunggah lalu ID-nya ikut terkirim', async () => {
    const draft = new ImageDraft('ORG_LOGO');
    draft.choose(image());
    const form = new FormData();
    expect(await draft.attach(form, 'logo_file_id')).toBe('');
    expect(form.get('logo_file_id')).toBe('f-baru');
  });
});

describe('foto toko', () => {
  it('FR-ORG-05 paling banyak lima foto termasuk yang sudah tersimpan', () => {
    const photos = new PhotoDraft('ORG_PHOTO');
    photos.add([image(), image(), image(), image()], ['f-1', 'f-2']);
    expect(photos.added).toHaveLength(MAX_ORG_PHOTOS - 2);
    expect(photos.remaining(['f-1', 'f-2'])).toBe(0);
  });

  it('FR-ORG-05 foto yang dihapus memberi ruang foto baru dan batal mengembalikannya', () => {
    const photos = new PhotoDraft('ORG_PHOTO');
    const stored = ['f-1', 'f-2', 'f-3', 'f-4', 'f-5'];
    photos.remove('f-2');
    expect(photos.kept(stored)).toEqual(['f-1', 'f-3', 'f-4', 'f-5']);
    expect(photos.remaining(stored)).toBe(1);
    photos.reset();
    expect(photos.kept(stored)).toEqual(stored);
  });

  it('FR-ORG-05 simpan mengirim foto yang dihapus dan foto baru', async () => {
    const photos = new PhotoDraft('ORG_PHOTO');
    photos.remove('f-1');
    photos.add([image()], ['f-1']);
    const form = new FormData();
    expect(await photos.attach(form, 'photo')).toBe('');
    expect(form.getAll('removed_photo')).toEqual(['f-1']);
    expect(form.getAll('added_photo')).toEqual(['f-baru']);
  });
});
