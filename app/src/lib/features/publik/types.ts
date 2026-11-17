import type { JastipSession } from '#lib/features/jastip/types.ts';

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

export interface PublicStoreProfile {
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
}

export interface PublicConsignorProfile {
  name: string;
  slug: string;
  description: string;
  district: string;
  city_name: string;
  has_nib: boolean;
  has_distribution_permit: boolean;
  has_halal_certificate: boolean;
  partner_count: number;
  products: PublicProductCard[];
}

export interface PublicJastiperProfile {
  name: string;
  slug: string;
  city_name: string;
  bio: string;
  tier: number;
  trust_limit: number;
  trust_held: number;
  is_frozen: boolean;
  sessions: JastipSession[];
}
