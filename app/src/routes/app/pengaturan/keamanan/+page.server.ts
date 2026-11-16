import { redirect } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import type { PasskeySummary } from '#lib/features/akun/types.ts';
import type { Actions, PageServerLoad } from './$types';

interface PasskeyResponse {
  id: string;
  name: string;
  created_at: string;
  last_used_at: string | null;
  is_synced: boolean;
  is_suspended: boolean;
}

export const load: PageServerLoad = async (event) => {
  const result = await callApi<PasskeyResponse[]>(event, { method: 'GET', path: '/auth/passkeys' });
  const passkeys: PasskeySummary[] = (result.envelope.data ?? []).map((passkey) => ({
    id: passkey.id,
    name: passkey.name,
    createdAt: passkey.created_at,
    lastUsedAt: passkey.last_used_at,
    isSynced: passkey.is_synced,
    isSuspended: passkey.is_suspended,
  }));
  return { passkeys };
};

export const actions: Actions = {
  logoutEverywhere: async (event) => {
    await callApi(event, { method: 'POST', path: '/auth/logout-all' });
    redirect(303, '/masuk');
  },
};
