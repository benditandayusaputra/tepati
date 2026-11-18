export type DemoRole = 'toko' | 'penitip' | 'jastiper' | 'pemesan';

export interface DemoAccount {
  email: string;
  label: string;
}

export const DEMO_PASSWORD = 'coba-tepati-2026';

export const DEMO_ACCOUNTS: Record<DemoRole, DemoAccount> = {
  toko: { email: 'toko@demo.tepati.id', label: 'Sebagai toko' },
  penitip: { email: 'penitip@demo.tepati.id', label: 'Sebagai penitip' },
  jastiper: { email: 'jastiper@demo.tepati.id', label: 'Sebagai jastiper' },
  pemesan: { email: 'pemesan@demo.tepati.id', label: 'Sebagai pemesan' },
};

export function demoAccountOf(role: string | null): DemoAccount | null {
  if (role === null || !Object.hasOwn(DEMO_ACCOUNTS, role)) return null;
  return DEMO_ACCOUNTS[role as DemoRole];
}

export const DEMO_CREDENTIALS_NOTE =
  'Akun demo dipakai bersama, jadi email dan kata sandinya tidak bisa diganti.';
