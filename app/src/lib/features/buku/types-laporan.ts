import type { Asset, Material, ReportRow } from './types';
import type { PeriodRange } from './period';

export type ActivityKind = 'OPERATING' | 'INVESTING' | 'FINANCING';

export interface CashItem {
  label: string;
  amount: number;
}

export interface CashActivity {
  kind: ActivityKind;
  items: CashItem[];
  total: number;
}

export interface CashFlow {
  period: PeriodRange;
  beginning: number;
  activities: CashActivity[];
  net_change: number;
  ending: number;
}

export type PartyKind = 'PARTNER' | 'ORDER' | 'NONE';

export interface AgingParty {
  key: string;
  kind: PartyKind;
  name: string;
  total: number;
  buckets: number[];
  oldest_date: string | null;
}

export interface AgingAccount {
  code: string;
  name: string;
  total: number;
  buckets: number[];
  parties: AgingParty[];
}

export interface AgingTotals {
  receivables: number;
  payables: number;
  receivables_over_second: number;
  payables_over_second: number;
}

export interface Aging {
  as_of: string;
  bucket_days: number[];
  totals: AgingTotals;
  receivables: AgingAccount[];
  payables: AgingAccount[];
}

export interface InventoryRow {
  code: string;
  name: string;
  location: string;
  amount: number;
}

export interface AssetCostRow {
  code: string;
  name: string;
  opening: number;
  additions: number;
  disposals: number;
  closing: number;
}

export interface SessionAmount {
  code: string;
  title: string;
  amount: number;
}

export interface ConsignedGoods {
  consignor_name: string;
  units: number;
  retail_value: number;
}

export interface Notes {
  period: PeriodRange;
  general: {
    name: string;
    form_label: string;
    address: string;
    activity: string;
    started_on: string;
  };
  statement: string;
  basis: string;
  policies: string[];
  cash: ReportRow[];
  receivables: AgingAccount[];
  inventory: InventoryRow[];
  fixed_assets: {
    rows: AssetCostRow[];
    accumulated: { opening: number; depreciation: number; released: number; closing: number };
    book_value: number;
  };
  payables: AgingAccount[];
  bucket_days: number[];
  deposits: SessionAmount[];
  consigned: ConsignedGoods[];
  confirmed_ratio_permil: number;
}

export interface TaxDue {
  month: string;
  amount: number;
  due_on: string;
  is_overdue: boolean;
}

export interface MonthRevenue {
  month: string;
  revenue: number;
}

export interface BookSummary {
  period: PeriodRange;
  cash: number;
  receivables: number;
  payables: number;
  revenue: number;
  net_profit: number;
  confirmed_ratio_permil: number;
  entry_count: number;
  trial_debit: number;
  trial_credit: number;
  months: MonthRevenue[];
  tax_due: TaxDue | null;
}

export type CheckCode =
  | 'MONTH_ENDED'
  | 'DEPRECIATION_POSTED'
  | 'NO_NEGATIVE_STOCK'
  | 'TRIAL_BALANCED'
  | 'NO_GOODS_IN_TRANSIT'
  | 'NO_OPEN_DISPUTES';

export interface ClosingCheck {
  code: CheckCode;
  is_passed: boolean;
  is_blocking: boolean;
  count: number;
  names: string[];
}

export interface ClosedPeriod {
  month: string;
  closed_at: string;
  reopened_at: string | null;
  reopen_reason: string;
  can_reopen: boolean;
}

export interface Periods {
  month: string;
  can_close: boolean;
  is_closed: boolean;
  last_closed: string | null;
  checklist: ClosingCheck[];
  periods: ClosedPeriod[];
}

export type TaxStatus = 'NO_TAX' | 'NOT_DUE' | 'UNRECORDED' | 'RECORDED' | 'PAID';
export type TaxNotice = 'NONE' | 'COOPERATIVE_LIMIT' | 'NOT_ELIGIBLE';
export type TaxLimit = 'NONE' | 'NEAR_LIMIT' | 'OVER_LIMIT';

export interface TaxMonth {
  month: string;
  revenue: number;
  cumulative_before: number;
  taxable_base: number;
  tax: number;
  status: TaxStatus;
  due_on: string;
  paid_on: string | null;
  paid_amount: number;
  ntpn: string;
}

export interface TaxYear {
  year: number;
  taxpayer_form: string;
  is_eligible: boolean;
  notice: TaxNotice;
  limit: TaxLimit;
  cumulative_revenue: number;
  limit_amount: number;
  limit_permil: number;
  due_day: number;
  total_tax: number;
  unpaid_tax: number;
  months: TaxMonth[];
}

export type ScheduleStatus = 'POSTED' | 'UNPOSTED' | 'PLANNED';

export interface ScheduleRow {
  month: string;
  charge: number;
  accumulated: number;
  book_value: number;
  status: ScheduleStatus;
}

export interface AssetSchedule {
  asset: Asset;
  rows: ScheduleRow[];
}

export type MovementKind = 'OPENING' | 'PURCHASE' | 'PRODUCTION_USE' | 'STOCKTAKE';

export interface MovementRow {
  id: string;
  date: string;
  kind: MovementKind;
  qty: number;
  value: number;
  packs: number | null;
  pack_content: number | null;
  balance_qty: number;
  balance_value: number;
  entry_id: string | null;
  production_id: string | null;
}

export interface Movements {
  material: Material;
  rows: MovementRow[];
}

export interface LedgerRow {
  entry_id: string;
  number: string;
  date: string;
  description: string;
  debit: number;
  credit: number;
  balance: number;
}

export interface AccountLedger {
  opening: number;
  rows: LedgerRow[];
}
