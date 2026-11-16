import { redirect } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import { text } from '#lib/server/forms.ts';
import type { Actions, PageServerLoad } from './$types';

interface SealKey {
  key_id: string;
  algorithm: string;
  public_key: string;
}

export const load: PageServerLoad = async (event) => {
  const result = await callApi<SealKey[]>(event, { method: 'GET', path: '/public/seal-keys' });
  return { keys: result.envelope.data ?? [] };
};

export const actions: Actions = {
  default: async (event) => {
    const code = text(await event.request.formData(), 'code').trim();
    redirect(303, `/cek/${encodeURIComponent(code)}`);
  },
};
