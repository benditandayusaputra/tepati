export interface Book {
  is_active: boolean;
  role: 'CONSIGNOR' | 'STORE' | 'JASTIPER';
  name: string;
  timezone: string;
  started_on?: string;
  today: string;
  target_margin_bps?: number;
}

export interface Account {
  code: string;
  name: string;
  group: string;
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
    operating_profit: number;
    other: ReportRow[];
    profit_before_tax: number;
    tax: number;
    net_profit: number;
  };
  position: {
    current_assets: ReportRow[];
    fixed_assets: ReportRow[];
    total_assets: number;
    liabilities: ReportRow[];
    equity: ReportRow[];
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
}

export interface PartnerProfit {
  partnership_id: string;
  name: string;
  sales: number;
  profit: number;
  margin_permil: number;
}
