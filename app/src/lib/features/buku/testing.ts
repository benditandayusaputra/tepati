import type { Account, Statements } from './types';
import type { CashFlow } from './types-laporan';

export function accountOf(overrides: Partial<Account> & Pick<Account, 'code' | 'name'>): Account {
  return {
    default_name: overrides.name,
    group: 'CURRENT_ASSET',
    parent_code: '',
    is_system: true,
    is_active: true,
    is_cash: false,
    balance: 0,
    can_deactivate: false,
    ...overrides,
  };
}

export function incomeOf(overrides: Partial<Statements['income']> = {}): Statements['income'] {
  return {
    revenue: [{ code: '4101', name: 'Penjualan', amount: 100_000 }],
    total_revenue: 100_000,
    cogs: 40_000,
    gross_profit: 60_000,
    expenses: [{ code: '6101', name: 'Beban kemasan', amount: 15_000 }],
    total_expenses: 15_000,
    operating_profit: 45_000,
    other: [],
    total_other: 0,
    profit_before_tax: 45_000,
    tax: 500,
    net_profit: 44_500,
    ...overrides,
  };
}

export function positionOf(
  overrides: Partial<Statements['position']> = {},
): Statements['position'] {
  return {
    current_assets: [{ code: '1101', name: 'Kas', amount: 80_000 }],
    total_current_assets: 80_000,
    fixed_assets: [{ code: '1501', name: 'Peralatan', amount: 20_000 }],
    total_fixed_assets: 20_000,
    total_assets: 100_000,
    liabilities: [{ code: '2101', name: 'Utang usaha', amount: 30_000 }],
    total_liabilities: 30_000,
    equity: [{ code: '3101', name: 'Modal pemilik', amount: 70_000 }],
    total_equity: 70_000,
    total_liabilities_equity: 100_000,
    ...overrides,
  };
}

export function cashFlowOf(overrides: Partial<CashFlow> = {}): CashFlow {
  return {
    period: { from: '2026-11-01', to: '2026-11-19' },
    beginning: 10_000,
    activities: [
      {
        kind: 'OPERATING',
        items: [{ label: 'Penerimaan dari pelanggan', amount: 50_000 }],
        total: 50_000,
      },
      { kind: 'INVESTING', items: [], total: 0 },
      { kind: 'FINANCING', items: [], total: 0 },
    ],
    net_change: 50_000,
    ending: 60_000,
    ...overrides,
  };
}
