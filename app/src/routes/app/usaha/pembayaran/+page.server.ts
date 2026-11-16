import { redirect } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import type { PaymentMethod } from '#lib/features/usaha/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  if (!organization || organization.type === 'STORE') redirect(303, '/app/usaha');
  const result = await callApi<PaymentMethod[]>(event, {
    method: 'GET',
    path: '/orgs/mine/payment-methods',
  });
  return { methods: result.envelope.data ?? [], timezone: organization.timezone };
};
