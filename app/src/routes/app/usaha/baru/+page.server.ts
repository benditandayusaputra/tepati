import { redirect } from '@sveltejs/kit';
import { failFrom, postJson, text } from '#lib/server/forms.ts';
import { baseValues } from '#lib/server/organization-form.ts';
import { loadProvinces } from '#lib/server/regions.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  if (organization) redirect(303, '/app/usaha');
  return { provinces: await loadProvinces(event) };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await event.request.formData();
    const values = { ...baseValues(form), type: text(form, 'type') };
    const result = await postJson(event, '/orgs', values);
    if (result.status !== 200) return failFrom(result, values);
    redirect(303, '/app/usaha');
  },
};
