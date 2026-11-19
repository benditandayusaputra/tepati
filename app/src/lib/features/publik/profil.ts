import { percentLabel } from '#lib/domain/consignment.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { PRICING_MODELS, STORE_KINDS } from '#lib/features/usaha/types.ts';
import type { ProfileFact, PublicConsignorProfile, PublicStoreProfile } from './types';

const JOINED_FORMAT = new Intl.DateTimeFormat('id-ID', {
  month: 'long',
  year: 'numeric',
  timeZone: 'Asia/Jakarta',
});

export function joinedLabel(iso: string): string {
  return `Bergabung ${JOINED_FORMAT.format(new Date(iso))}`;
}

export function partnerLabel(count: number): string {
  return count === 0 ? 'Belum punya mitra aktif' : `${count} mitra aktif`;
}

export interface Legality {
  has_nib: boolean;
  has_distribution_permit: boolean;
  has_halal_certificate: boolean;
}

export function legalityOf(profile: Legality): string[] {
  return [
    ...(profile.has_nib ? ['NIB'] : []),
    ...(profile.has_distribution_permit ? ['Izin edar'] : []),
    ...(profile.has_halal_certificate ? ['Sertifikat halal'] : []),
  ];
}

export function photosOf(photoIDs: string[] | null): string[] {
  return photoIDs ?? [];
}

const NOT_SET = 'Belum diisi';

function priceRange(prices: number[]): string {
  if (prices.length === 0) return NOT_SET;
  const low = Math.min(...prices);
  const high = Math.max(...prices);
  return low === high ? formatRupiah(low) : `${formatRupiah(low)} sampai ${formatRupiah(high)}`;
}

export function consignorFacts(profile: PublicConsignorProfile): ProfileFact[] {
  const prices = profile.products.flatMap((product) =>
    product.retail_price === null ? [] : [product.retail_price],
  );
  return [
    {
      icon: 'keranjang',
      label: 'Kategori produk',
      value: profile.categories.join(', ') || NOT_SET,
    },
    { icon: 'dompet', label: 'Harga jual saran', value: priceRange(prices) },
    {
      icon: 'antar',
      label: 'Jangkauan antar',
      value: profile.delivery_radius_km > 0 ? `Sampai ${profile.delivery_radius_km} km` : NOT_SET,
    },
    { icon: 'kotak', label: 'Kirim sampel', value: profile.can_send_samples ? 'Bisa' : 'Tidak' },
    {
      icon: 'segel',
      label: 'Legalitas',
      value: legalityOf(profile).join(', ') || 'Belum dinyatakan',
    },
  ];
}

function commissionOf(profile: PublicStoreProfile): string {
  if (profile.commission_min_bps === null || profile.commission_max_bps === null) return NOT_SET;
  return `${percentLabel(profile.commission_min_bps)} sampai ${percentLabel(profile.commission_max_bps)}`;
}

export function storeFacts(profile: PublicStoreProfile): ProfileFact[] {
  const models = profile.accepted_models.map((model) => PRICING_MODELS[model] ?? model);
  return [
    { icon: 'toko', label: 'Jenis toko', value: STORE_KINDS[profile.store_kind] ?? 'Toko' },
    {
      icon: 'keranjang',
      label: 'Menerima kategori',
      value: profile.categories.join(', ') || 'Semua kategori',
    },
    { icon: 'dompet', label: 'Komisi', value: commissionOf(profile) },
    { icon: 'perjanjian', label: 'Model titip', value: models.join(', ') || NOT_SET },
    { icon: 'lokasi', label: 'Alamat', value: profile.address || NOT_SET },
  ];
}
