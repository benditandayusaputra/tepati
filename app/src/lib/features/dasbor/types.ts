import type { DeliveryPlan } from '#lib/features/antar/types.ts';
import type { JastipSession } from '#lib/features/jastip/types.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import type { IconName } from '#lib/ui/ikon.ts';
import type { KpiTone, TileTone } from '#lib/ui/types.ts';

export type Side = 'CONSIGNOR' | 'STORE';
export type InsightLevel = 'HIGH' | 'MEDIUM' | 'LOW';
export type InsightCode =
  'INS-01' | 'INS-02' | 'INS-03' | 'INS-06' | 'INS-16' | 'INS-11' | 'INS-12';

export interface Period {
  from: string;
  to: string;
}

export interface CountAmount {
  count: number;
  amount: number;
}

export interface Insight {
  code: InsightCode;
  level: InsightLevel;
  subject_id: string;
  partnership_id: string | null;
  subject_name: string;
  partner_name: string;
  number: string;
  units: number;
  days: number;
  amount: number;
  due_at: string | null;
}

export interface BusinessDay {
  date: string;
  units_sold: number;
  gross_amount: number;
  own_share_amount: number;
}

export interface TopProduct {
  product_id: string;
  product_name: string;
  units_sold: number;
  gross_amount: number;
  own_share_amount: number;
}

export interface TopPartner {
  partner_org_id: string;
  partner_name: string;
  units_sold: number;
  gross_amount: number;
  own_share_amount: number;
}

export interface BusinessDashboard {
  side: Side;
  timezone: string;
  period: Period;
  totals: {
    active_partners: number;
    units_on_hand: number;
    units_sold: number;
    gross_amount: number;
    store_share_amount: number;
    consignor_share_amount: number;
  };
  settlements: {
    unpaid: CountAmount;
    overdue: CountAmount;
    due_soon: CountAmount;
  };
  net_profit: number | null;
  daily: BusinessDay[];
  top_products: TopProduct[];
  top_partners: TopPartner[];
  insights: Insight[];
}

export interface SessionProgress {
  id: string;
  title: string;
  status: string;
  order_deadline: string;
  order_quota: number;
  orders: number;
  units_ordered: number;
  units_bought: number;
}

export interface JastiperSummary {
  timezone: string;
  period: Period;
  tier: number;
  trust_limit: number;
  trust_held: number;
  is_frozen: boolean;
  orders_count: number;
  money_received: number;
  fee_earned: number;
  refunds: { count: number; amount: number; overdue_count: number; next_due_at: string | null };
  daily: { date: string; orders: number; amount: number }[];
  sessions: SessionProgress[];
  insights: Insight[];
}

export interface RunningOrder {
  id: string;
  number: string;
  status: string;
  session_title: string;
  jastiper_name: string;
  estimate_total: number;
  bill_total: number | null;
  agreed_at: string;
  bill_issued_at: string | null;
  shipped_at: string | null;
  received_at: string | null;
}

export interface BuyerSummary {
  period: Period;
  spent_amount: number;
  held: { jastiper_org_id: string; jastiper_name: string; amount: number }[];
  orders: RunningOrder[];
}

export type Home =
  | {
      kind: 'usaha';
      dashboard: BusinessDashboard | null;
      plans: DeliveryPlan[];
      partnerships: PartnershipSummary[];
    }
  | { kind: 'jastiper'; dashboard: JastiperSummary | null }
  | { kind: 'pemesan'; dashboard: BuyerSummary | null; sessions: JastipSession[] };

export interface Kpi {
  key: string;
  label: string;
  value: string;
  caption: string;
  tone: KpiTone;
  icon?: IconName;
  accent?: TileTone;
}

export interface Advice {
  title: string;
  body: string;
  actionLabel: string;
  href: string;
  levelLabel: string;
  level: InsightLevel;
}

export type MetricKey = 'gross_amount' | 'own_share_amount' | 'units_sold' | 'orders' | 'amount';

export type DayValues = { date: string } & Partial<Record<MetricKey, number>>;

export interface Metric {
  key: MetricKey;
  label: string;
  title: string;
  format: (value: number) => string;
}

export type MetricList = [Metric, ...Metric[]];
