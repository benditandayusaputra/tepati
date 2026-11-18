import type { BatchStatus } from '#lib/domain/stok.ts';

export type PricingModel = 'FIXED_DEPOSIT' | 'COMMISSION';
export type Side = 'STORE' | 'CONSIGNOR';

export interface Product {
  id: string;
  sku: string;
  name: string;
  category_code: string;
  category_name: string;
  unit: string;
  description: string;
  composition: string;
  net_content: string;
  photo_file_id: string | null;
  suggested_retail_price: number | null;
  suggested_deposit_price: number | null;
  shelf_life_days: number | null;
  is_perishable: boolean;
  is_seeking_stores: boolean;
  is_archived: boolean;
  public_url: string;
}

export interface PublicProduct {
  product: Product;
  consignor_name: string;
  consignor_slug: string;
  city_name: string;
  nib: string;
  distribution_permit: string;
  halal_certificate: string;
  stores: { name: string; slug: string; address: string; city_name: string }[];
}

export interface StoreCard {
  id: string;
  name: string;
  slug: string;
  whatsapp: string;
  city_name: string;
  store_kind: string;
  commission_min_bps: number | null;
  commission_max_bps: number | null;
  accepted_models: string[];
  categories: string[];
  distance_km: number | null;
  distance_label: string;
  is_own: boolean;
  is_partner: boolean;
  reputation_label: string;
  match: { score: number; label: string; reasons: string[] } | null;
}

export interface DirectoryResult {
  stores: StoreCard[];
  radius_km: number;
  is_radius_wider: boolean;
  needs_origin: boolean;
  next_cursor: string;
}

export interface Terms {
  settlement_schedule: string;
  settlement_cutoff_minute: number | null;
  payment_term_days: number;
  count_rhythm: string;
  standing_weekdays: number[];
  standing_window: { start: number; end: number } | null;
  notice_cutoff_days: number;
  notice_cutoff_minutes: number;
  failed_delivery_fee: number;
  note: string;
}

export interface ProposalItem {
  product_id: string;
  product_name: string;
  sku: string;
  unit: string;
  pricing_model: PricingModel;
  model_label: string;
  retail_price: number;
  deposit_price: number | null;
  commission_bps: number | null;
  consignor_per_unit: number;
  store_per_unit: number;
  changed_fields: string[];
  is_new: boolean;
}

export interface Revision {
  no: number;
  author_org_id: string;
  author_name: string;
  terms: Terms;
  message: string;
  offer_document_id: string;
  created_at: string;
  changed_terms: string[];
  items: ProposalItem[];
}

export interface AgreementText {
  summary: string[];
  clauses: { heading: string; paragraphs: string[] }[];
}

export interface ProposalSummary {
  id: string;
  number: string;
  kind: 'NEW' | 'ADD_PRODUCT';
  status: 'OPEN' | 'ACCEPTED' | 'DECLINED' | 'WITHDRAWN' | 'EXPIRED';
  other_name: string;
  is_my_turn: boolean;
  revision_no: number;
  is_incoming: boolean;
  expires_at: string;
  updated_at: string;
  consignor_org_id: string;
  store_org_id: string;
}

export interface ProposalDetail extends ProposalSummary {
  my_side: string;
  decision_reason: string;
  partnership_id: string | null;
  revisions: Revision[];
  text: AgreementText;
}

export interface PartnershipSummary {
  id: string;
  status: 'ACTIVE' | 'ENDING' | 'ENDED' | 'ENDED_UNRESOLVED';
  partner_name: string;
  partner_org_id: string;
  consignor_org_id: string;
  store_org_id: string;
  store_timezone: string;
  started_at: string;
  show_on_public: boolean;
  ending_effective_on: string | null;
  stock_units: number;
  unpaid_amount: number;
  credit_balance: number;
  open_disputes: number;
}

export interface AgreementLine {
  product_id: string;
  product_name: string;
  sku: string;
  unit: string;
  pricing_model: PricingModel;
  model_label: string;
  retail_price: number;
  consignor_per_unit: number;
  store_per_unit: number;
  is_discontinued: boolean;
}

export interface AgreementVersion {
  id: string;
  version: number;
  status: 'ACTIVE' | 'SUPERSEDED';
  created_at: string;
  document_id: string | null;
  document_number: string;
  settlement_schedule: string;
  settlement_cutoff_minute: number | null;
  payment_term_days: number;
  count_rhythm: string;
  standing_label: string;
  cutoff_label: string;
  failed_delivery_fee_label: string;
  note: string;
  lines: AgreementLine[];
}

export interface PartnershipDetail extends PartnershipSummary {
  my_type: 'STORE' | 'CONSIGNOR';
  agreements: AgreementVersion[];
  documents: { id: string; number: string; kind: string; status: string; created_at: string }[];
  blockers: { kind: string; label: string }[];
}

export interface Batch {
  id: string;
  product_id: string;
  product_name: string;
  unit: string;
  expiry_date: string | null;
  stocked_at: string;
  drop_id: string;
  drop_number: string;
  remaining: number;
  status: BatchStatus;
  age_days: number;
}

export interface Holding {
  product_id: string;
  product_name: string;
  unit: string;
  partnership_id: string;
  partner_name: string;
  units: number;
  shelf_life_days: number | null;
  nearest_expiry: string | null;
  status: BatchStatus;
}
