import type { Account } from './types';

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
