import { redirect } from '@sveltejs/kit';
import type { Closure } from '#lib/features/jadwal/types.ts';
import { failFrom, postJson, text } from '#lib/server/forms.ts';
import type { Actions, PageServerLoad } from './$types';

const FIELDS = ['kind', 'starts_at', 'ends_at', 'reason', 'pickup_until'] as const;

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  if (organization?.type !== 'STORE') redirect(303, '/app');
  return { store: organization };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await event.request.formData();
    const values = Object.fromEntries(FIELDS.map((field) => [field, text(form, field)]));
    const result = await postJson<Closure>(event, '/schedule/closures', values);
    if (result.status !== 200 || !result.envelope.data) return failFrom(result, values);
    return { closure: result.envelope.data };
  },
};
