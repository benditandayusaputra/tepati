export interface Book {
  is_active: boolean;
  role: 'CONSIGNOR' | 'STORE' | 'JASTIPER';
  name: string;
  timezone: string;
  started_on?: string;
  taxpayer_form?: string;
  today: string;
  target_margin_bps?: number;
}

export interface Account {
  code: string;
  name: string;
  default_name: string;
  group: string;
  parent_code: string;
  is_system: boolean;
  is_active: boolean;
  is_cash: boolean;
  balance: number;
  can_deactivate: boolean;
}

export interface JournalLine {
  account: string;
  account_name: string;
  debit: number;
  credit: number;
  partnership_id: string;
}

export interface JournalEntry {
  id: string;
  number: string;
  date: string;
  kind: string;
  source_number: string;
  confirmation: string;
  description: string;
  reverses_id: string | null;
  is_reversed: boolean;
  lines: JournalLine[];
}

export interface ReportRow {
  code: string;
  name: string;
  amount: number;
}

export interface TrialRow {
  code: string;
  name: string;
  debit: number;
  credit: number;
}

export interface Statements {
  income: {
    revenue: ReportRow[];
    total_revenue: number;
    cogs: number;
    gross_profit: number;
    expenses: ReportRow[];
    total_expenses: number;
    operating_profit: number;
    other: ReportRow[];
    total_other: number;
    profit_before_tax: number;
    tax: number;
    net_profit: number;
  };
  position: {
    current_assets: ReportRow[];
    total_current_assets: number;
    fixed_assets: ReportRow[];
    total_fixed_assets: number;
    total_assets: number;
    liabilities: ReportRow[];
    total_liabilities: number;
    equity: ReportRow[];
    total_equity: number;
    total_liabilities_equity: number;
  };
  trial: { rows: TrialRow[]; total_debit: number; total_credit: number };
  confirmed_ratio_permil: number;
  entry_count: number;
}

export interface Material {
  id: string;
  name: string;
  unit: string;
  kind: string;
  qty: number;
  value: number;
}

export interface ProductCost {
  product_id: string;
  name: string;
  qty: number;
  value: number;
  has_recipe: boolean;
  standard_cost: number;
  standard_cents: number;
}

export interface CostView {
  yield: number;
  conversion_cost: number;
  items: { material_id: string; name: string; unit: string; qty: number; is_per_unit: boolean }[];
  standard_cost: number;
  standard_cents: number;
  suggested_deposit: number;
  suggested_retail: number;
  target_bps: number;
}

export interface Asset {
  id: string;
  name: string;
  account: string;
  acquired_on: string;
  cost: number;
  useful_months: number;
  method: string;
  accumulated: number;
  book_value: number;
  monthly: number;
  is_disposed: boolean;
  disposed_on: string | null;
  disposal_proceeds: number | null;
}

export interface ProfitComponents {
  sales: number;
  commission: number;
  cogs: number;
  unsold: number;
  shrinkage: number;
  compensation: number;
  delivery: number;
  profit: number;
  margin_permil: number;
}

export interface PartnerProfit extends ProfitComponents {
  partnership_id: string;
  name: string;
}

export interface PartnerReport {
  partners: PartnerProfit[];
  total: ProfitComponents;
}

export interface EntriesPage {
  entries: JournalEntry[];
  total: number;
  page: number;
  size: number;
}
