import type { GeoPoint } from '#lib/features/cari/types.ts';
import type { IconName } from '#lib/ui/ikon.ts';

export interface ProfileFact {
  icon: IconName;
  label: string;
  value: string;
}

export interface DayHours {
  weekday: number;
  open: { start: number; end: number }[];
}

export interface PublicStoreStatus {
  name: string;
  timezone: string;
  status: 'OPEN' | 'CLOSED_TODAY' | 'CLOSED_UNTIL';
  reopen_on: string | null;
  hours: DayHours[];
}

export interface Showcase {
  whatsapp: string;
  logo_file_id: string | null;
  photo_file_ids: string[] | null;
  location: GeoPoint | null;
  joined_at: string;
  partner_count: number;
}

export interface PublicStoreProfile extends Showcase {
  id: string;
  name: string;
  slug: string;
  description: string;
  address: string;
  district: string;
  city_name: string;
  store_kind: string;
  commission_min_bps: number | null;
  commission_max_bps: number | null;
  accepted_models: string[];
  requirements: string;
  categories: string[];
}

export interface PublicProductCard {
  name: string;
  sku: string;
  unit: string;
  description: string;
  retail_price: number | null;
  photo_file_id: string | null;
  category_name: string;
}

export interface PublicConsignorProfile extends Showcase {
  name: string;
  slug: string;
  description: string;
  district: string;
  city_name: string;
  has_nib: boolean;
  has_distribution_permit: boolean;
  has_halal_certificate: boolean;
  can_send_samples: boolean;
  delivery_radius_km: number;
  categories: string[];
  products: PublicProductCard[];
}
