import { redirect } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import { failFrom, postJson, text } from '#lib/server/forms.ts';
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
  password: async (event) => {
    const form = await event.request.formData();
    const result = await postJson(event, '/auth/password', {
      current_password: text(form, 'current_password'),
      password: text(form, 'password'),
      password_repeat: text(form, 'password_repeat'),
    });
    if (result.status !== 200) return failFrom(result, {}, 'password');
    return { savedSection: 'password' };
  },
  logoutEverywhere: async (event) => {
    await callApi(event, { method: 'POST', path: '/auth/logout-all' });
    redirect(303, '/masuk');
  },
};
