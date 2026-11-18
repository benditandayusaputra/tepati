import { GROUP_LABELS, GROUP_ORDER } from './labels-laporan';
import type { Account } from './types';

export interface AccountOption {
  value: string;
  label: string;
}

export interface AccountGroup {
  key: string;
  label: string;
  accounts: Account[];
}

export function accountLabel(account: Pick<Account, 'code' | 'name'>): string {
  return `${account.code} ${account.name}`;
}

function optionsOf(accounts: Account[]): AccountOption[] {
  return accounts.map((account) => ({ value: account.code, label: accountLabel(account) }));
}

export function groupAccounts(accounts: Account[]): AccountGroup[] {
  return GROUP_ORDER.map((key) => ({
    key,
    label: GROUP_LABELS[key] ?? key,
    accounts: accounts.filter((account) => account.group === key),
  })).filter((group) => group.accounts.length > 0);
}

export function parentOptions(accounts: Account[]): AccountOption[] {
  return optionsOf(accounts.filter((account) => account.is_system && account.is_active));
}

export function cashOptions(accounts: Account[]): AccountOption[] {
  return optionsOf(accounts.filter((account) => account.is_cash && account.is_active));
}

export function activeOptions(accounts: Account[]): AccountOption[] {
  return optionsOf(accounts.filter((account) => account.is_active));
}

export function matchesAccount(account: Account, query: string): boolean {
  const needle = query.trim().toLocaleLowerCase('id-ID');
  return accountLabel(account).toLocaleLowerCase('id-ID').includes(needle);
}
