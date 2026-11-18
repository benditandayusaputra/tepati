import { redirect } from '@sveltejs/kit';
import type { DeliveryAddress } from '#lib/features/akun/addresses.ts';
import { callApi } from '#lib/server/api.ts';
import { failFrom, sendJson, text } from '#lib/server/forms.ts';
import { loadData } from '#lib/server/load.ts';
import { loadProvinces } from '#lib/server/regions.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const [addresses, provinces] = await Promise.all([
    loadData<DeliveryAddress[]>(event, '/auth/me/addresses'),
    loadProvinces(event),
  ]);
  return { addresses, provinces };
};

export const actions: Actions = {
  profile: async (event) => {
    const form = await event.request.formData();
    const values = { full_name: text(form, 'full_name'), whatsapp: text(form, 'whatsapp') };
    const result = await sendJson(event, { method: 'PATCH', path: '/auth/me', body: values });
    if (result.status !== 200) return failFrom(result, values, 'profile');
    return { savedSection: 'profile' };
  },
  logout: async (event) => {
    await callApi(event, { method: 'POST', path: '/auth/logout' });
    redirect(303, '/masuk');
  },
};
