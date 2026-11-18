import type { SessionCard } from '#lib/features/jastip/types.ts';
import type { StoreCard } from '#lib/features/titip/types.ts';

export interface GeoPoint {
  latitude: number;
  longitude: number;
}

export type StoreListing = StoreCard & {
  description: string;
  logo_file_id: string | null;
  photo_file_ids: string[] | null;
  location: GeoPoint | null;
};

export interface StoreResult {
  stores: StoreListing[];
  radius_km: number;
  is_radius_wider: boolean;
  needs_origin: boolean;
  next_cursor: string;
}

export interface ConsignorListing {
  id: string;
  name: string;
  slug: string;
  whatsapp: string;
  description: string;
  city_name: string;
  logo_file_id: string | null;
  photo_file_ids: string[] | null;
  location: GeoPoint | null;
  has_distribution_permit: boolean;
  has_halal_certificate: boolean;
  can_send_samples: boolean;
  categories: string[];
  product_names: string[];
  product_count: number;
  price_min: number;
  price_max: number;
  distance_km: number | null;
  distance_label: string;
  is_own: boolean;
  is_partner: boolean;
}

export interface ConsignorResult {
  consignors: ConsignorListing[];
  radius_km: number;
  is_radius_wider: boolean;
  needs_origin: boolean;
  next_cursor: string;
}

export type SessionListing = SessionCard & {
  city_name: string;
  location: GeoPoint;
  photo_file_ids: string[] | null;
  distance_km: number | null;
  distance_label: string;
};

export interface ListingFact {
  label: string;
  value: string;
}

export interface ListingAction {
  label: string;
  href: string;
  isPrimary: boolean;
}

export type ListingKind = 'toko' | 'penitip' | 'jastip';

export interface Listing {
  id: string;
  kind: ListingKind;
  title: string;
  subtitle: string;
  photoIDs: string[];
  location: GeoPoint | null;
  distanceLabel: string;
  badges: string[];
  description: string;
  facts: ListingFact[];
  actions: ListingAction[];
  status: string;
}

export type SearchView = 'daftar' | 'peta';
