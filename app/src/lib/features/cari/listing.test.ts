import { describe, expect, it } from 'vitest';
import { consignorListingOf, storeListingOf } from './listing';
import type { ConsignorListing, StoreListing } from './types';

const STORE: StoreListing = {
  id: 'toko-1',
  name: 'Warung Bu Sri',
  slug: 'warung-bu-sri',
  whatsapp: '6281200000000',
  description: 'Warung dekat sekolah',
  city_name: 'Kota Semarang',
  store_kind: 'WARUNG',
  commission_min_bps: 1000,
  commission_max_bps: 1500,
  accepted_models: ['COMMISSION'],
  categories: ['ROTI_KUE_BASAH'],
  distance_km: 1.2,
  distance_label: '1,2 km',
  is_own: false,
  is_partner: false,
  reputation_label: 'Baru',
  match: null,
  logo_file_id: 'logo-1',
  photo_file_ids: ['foto-1'],
  location: { latitude: -6.96, longitude: 110.41 },
};

const CONSIGNOR: ConsignorListing = {
  id: 'penitip-1',
  name: 'Dapur Bu Rini',
  slug: 'dapur-bu-rini',
  whatsapp: '6281300000000',
  description: '',
  city_name: 'Kota Semarang',
  logo_file_id: null,
  photo_file_ids: null,
  location: null,
  has_distribution_permit: true,
  has_halal_certificate: true,
  can_send_samples: false,
  categories: ['ROTI_KUE_BASAH'],
  product_names: ['Bakpia Kacang'],
  product_count: 1,
  price_min: 15000,
  price_max: 15000,
  distance_km: 2,
  distance_label: '± 2,0 km',
  is_own: false,
  is_partner: false,
};

const GUEST = { isSignedIn: false, categoryNames: { ROTI_KUE_BASAH: 'Roti dan kue basah' } };

describe('kartu galeri toko (FR-DIR-01)', () => {
  it('memakai foto usaha lebih dulu, lalu logo', () => {
    expect(storeListingOf(STORE, GUEST).photoIDs).toEqual(['foto-1', 'logo-1']);
  });

  it('mengarahkan tamu ke halaman masuk sebelum mengajukan kerja sama (FR-DIR-10)', () => {
    const [primary] = storeListingOf(STORE, GUEST).actions;
    expect(primary?.label).toBe('Ajukan kerja sama');
    expect(primary?.href.startsWith('/masuk?ke=')).toBe(true);
  });

  it('menandai toko yang sudah bermitra tanpa ajakan baru (BR-DIR-02)', () => {
    const listing = storeListingOf({ ...STORE, is_partner: true }, GUEST);
    expect(listing.status).toBe('Sudah bermitra');
    expect(listing.actions.map((action) => action.label)).toEqual(['Lihat profil toko']);
  });
});

describe('kartu galeri penitip (FR-DIR-02)', () => {
  it('menampilkan tanda halal dan izin edar serta harga tunggal', () => {
    const listing = consignorListingOf(CONSIGNOR, GUEST);
    expect(listing.badges).toEqual(['Halal', 'Izin edar']);
    expect(listing.facts.find((fact) => fact.label === 'Harga jual saran')?.value).toBe('Rp15.000');
    expect(listing.photoIDs).toEqual([]);
  });
});
