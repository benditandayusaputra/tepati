import { describe, expect, it } from 'vitest';
import { consignorFacts, joinedLabel, legalityOf, partnerLabel, photosOf } from './profil';
import type { PublicConsignorProfile } from './types';

describe('profil publik mitra (FR-PUB-02, FR-PUB-03)', () => {
  it('menyebut bulan dan tahun bergabung di zona WIB', () => {
    expect(joinedLabel('2026-10-31T18:00:00Z')).toBe('Bergabung November 2026');
  });

  it('menyebut jumlah mitra aktif', () => {
    expect(partnerLabel(0)).toBe('Belum punya mitra aktif');
    expect(partnerLabel(3)).toBe('3 mitra aktif');
  });

  it('mendaftar legalitas yang dinyatakan saja', () => {
    expect(
      legalityOf({ has_nib: true, has_distribution_permit: false, has_halal_certificate: true }),
    ).toEqual(['NIB', 'Sertifikat halal']);
  });

  it('memperlakukan foto kosong sebagai daftar kosong', () => {
    expect(photosOf(null)).toEqual([]);
  });
});

const KUE_BOLU: PublicConsignorProfile = {
  name: 'Kue Bolu Dewi',
  slug: 'kue-bolu-dewi',
  description: '',
  district: 'Lowokwaru',
  city_name: 'Kota Malang',
  has_nib: true,
  has_distribution_permit: false,
  has_halal_certificate: false,
  can_send_samples: true,
  delivery_radius_km: 10,
  categories: ['Roti dan kue basah'],
  products: [
    {
      name: 'Bolu Pandan',
      sku: 'BLU-1',
      unit: 'loyang',
      description: '',
      retail_price: 45000,
      photo_file_id: null,
      category_name: 'Roti dan kue basah',
    },
    {
      name: 'Bolu Coklat',
      sku: 'BLU-2',
      unit: 'loyang',
      description: '',
      retail_price: 50000,
      photo_file_id: null,
      category_name: 'Roti dan kue basah',
    },
  ],
  whatsapp: '6281200000000',
  logo_file_id: null,
  photo_file_ids: null,
  location: null,
  joined_at: '2026-11-01T00:00:00Z',
  partner_count: 2,
};

describe('fakta profil penitip', () => {
  it('merangkum kisaran harga, jangkauan antar, sampel, dan legalitas', () => {
    const values = Object.fromEntries(
      consignorFacts(KUE_BOLU).map((fact) => [fact.label, fact.value]),
    );
    expect(values['Harga jual saran']).toBe('Rp45.000 sampai Rp50.000');
    expect(values['Jangkauan antar']).toBe('Sampai 10 km');
    expect(values['Kirim sampel']).toBe('Bisa');
    expect(values['Legalitas']).toBe('NIB');
  });
});
