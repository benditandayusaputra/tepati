import type { OrganizationType } from '#lib/features/navigasi/roles.ts';
import type { IconName } from '#lib/ui/ikon.ts';

export interface OrganizationSummary {
  id: string;
  type: OrganizationType;
  slug: string;
  name: string;
  timezone: string;
}

export interface Region {
  code: string;
  name: string;
}

export interface Category {
  code: string;
  name: string;
  is_food: boolean;
}

export interface Organization extends OrganizationSummary {
  description: string;
  whatsapp: string;
  address: string;
  province_code: string;
  province_name: string;
  city_code: string;
  city_name: string;
  district: string;
  location: { latitude: number; longitude: number } | null;
  logo_file_id: string | null;
  is_listed: boolean;
}

export interface StoreProfile {
  store_kind: string;
  accepted_models: string[];
  commission_min_bps: number | null;
  commission_max_bps: number | null;
  consignor_requirements: string;
  accepted_category_codes: string[];
}

export interface ConsignorProfile {
  delivery_radius_km: number | null;
  delivery_weekdays: number[];
  target_store_kinds: string[];
  nib: string;
  distribution_permit: string;
  halal_certificate: string;
  can_send_samples: boolean;
}

export interface JastiperProfile {
  home_city_code: string;
  frequent_city_codes: string[];
  categories: string[];
  bio: string;
}

export interface MyOrganization {
  organization: Organization;
  store_profile: StoreProfile | null;
  consignor_profile: ConsignorProfile | null;
  jastiper_profile: JastiperProfile | null;
  photos: string[];
  completeness: { done: number; total: number; missing: string[] };
  listing_blockers: string[];
}

export interface PaymentMethod {
  id: string;
  method: 'CASH' | 'BANK_TRANSFER' | 'QRIS';
  bank_name: string;
  masked_account: string;
  account_holder: string;
  note: string;
  cooling_until: string | null;
  is_cooling: boolean;
  holder_differs_from_name: boolean;
}

export const ORGANIZATION_TYPE_LABELS: Record<OrganizationType, string> = {
  STORE: 'Toko',
  CONSIGNOR: 'Penitip',
  JASTIPER: 'Jastiper',
};

export interface TypeProfile {
  section: 'store' | 'consignor' | 'jastiper';
  icon: IconName;
  caption: string;
}

export const TYPE_PROFILE: Record<OrganizationType, TypeProfile> = {
  STORE: {
    section: 'store',
    icon: 'toko',
    caption: 'Jenis toko, model harga, komisi, dan syarat.',
  },
  CONSIGNOR: {
    section: 'consignor',
    icon: 'antar',
    caption: 'Jangkauan antar, hari antar, dan izin.',
  },
  JASTIPER: { section: 'jastiper', icon: 'tas', caption: 'Kategori belanja dan bio singkat.' },
};

export const STORE_KINDS: Record<string, string> = {
  WARUNG: 'Warung',
  MINIMARKET: 'Minimarket',
  OLEH_OLEH: 'Toko oleh-oleh',
  KANTIN: 'Kantin',
  KAFE: 'Kafe',
  TOKO_KUE: 'Toko kue',
  KOPERASI: 'Koperasi',
  KIOS_PASAR: 'Kios pasar',
  LAINNYA: 'Lainnya',
};

export const PRICING_MODELS: Record<string, string> = {
  FIXED_DEPOSIT: 'Harga setor tetap',
  COMMISSION: 'Komisi dari harga jual',
};

export const WEEKDAYS = ['Minggu', 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu'];

export function asOptions(labels: Record<string, string>) {
  return Object.entries(labels).map(([value, label]) => ({ value, label }));
}
