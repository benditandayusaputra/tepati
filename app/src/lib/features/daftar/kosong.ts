import type { Role } from '#lib/features/navigasi/roles.ts';
import type { EmptyState, RoleEmpty } from './types';

const BUSINESS_ONLY = 'Daftar ini untuk usaha titip jual.';

export function isPartnerRole(role: Role): boolean {
  return role === 'penitip' || role === 'toko';
}

export function businessEmpty(states: { penitip: EmptyState; toko: EmptyState }): RoleEmpty {
  return {
    ...states,
    jastiper: {
      message: BUSINESS_ONLY,
      icon: 'toko',
      action: { label: 'Kembali ke beranda', href: '/app' },
    },
    pemesan: {
      message: BUSINESS_ONLY,
      icon: 'toko',
      action: { label: 'Buka usaha', href: '/app/usaha/baru' },
    },
  };
}
