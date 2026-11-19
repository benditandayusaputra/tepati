import { describe, expect, it } from 'vitest';
import { baseRequests, photoRequests } from './organization-form';

describe('simpan profil dasar', () => {
  it('FR-ORG-01 tanpa logo dan lokasi hanya memperbarui profil dasar', () => {
    const form = new FormData();
    form.set('name', 'Warung Bu Sari');
    const requests = baseRequests(form);
    expect(requests.map((request) => request.path)).toEqual(['/orgs/mine']);
  });

  it('FR-ORG-03 titik peta ikut disimpan sebagai lokasi usaha', () => {
    const form = new FormData();
    form.set('latitude', '-6.966667');
    form.set('longitude', '110.416664');
    expect(baseRequests(form)).toContainEqual({
      method: 'PUT',
      path: '/orgs/mine/location',
      body: { latitude: -6.966667, longitude: 110.416664 },
    });
  });

  it('FR-ORG-01 logo baru dipasang setelah profil dasar tersimpan', () => {
    const form = new FormData();
    form.set('logo_file_id', 'f-logo');
    const requests = baseRequests(form);
    expect(requests.at(-1)).toEqual({
      method: 'PUT',
      path: '/orgs/mine/logo',
      body: { file_id: 'f-logo' },
    });
  });
});

describe('simpan foto toko', () => {
  it('FR-ORG-05 foto dihapus dulu sebelum foto baru ditambahkan', () => {
    const form = new FormData();
    form.append('added_photo', 'f-baru');
    form.append('removed_photo', 'f-lama');
    expect(photoRequests(form)).toEqual([
      { method: 'DELETE', path: '/orgs/mine/photos/f-lama' },
      { method: 'POST', path: '/orgs/mine/photos', body: { file_id: 'f-baru' } },
    ]);
  });

  it('FR-ORG-05 ID foto tidak bisa keluar dari jalur foto', () => {
    const form = new FormData();
    form.append('removed_photo', '../logo');
    expect(photoRequests(form)[0]?.path).toBe('/orgs/mine/photos/..%2Flogo');
  });
});
