import { error } from '@sveltejs/kit';
import type { DeliveryAddress } from '#lib/features/akun/addresses.ts';
import type { PublicSession } from '#lib/features/jastip/types.ts';
import { callApi } from '#lib/server/api.ts';
import { loadOptional } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

const NO_ADDRESSES: DeliveryAddress[] = [];

export const load: PageServerLoad = async (event) => {
  const result = await callApi<PublicSession>(event, {
    method: 'GET',
    path: `/public/jastip/${encodeURIComponent(event.params.kode)}`,
  });
  if (result.status !== 200 || !result.envelope.data) error(404, result.envelope.message);
  const isSignedIn = Boolean(event.locals.user);
  const addresses = isSignedIn
    ? await loadOptional(event, '/auth/me/addresses', NO_ADDRESSES)
    : NO_ADDRESSES;
  return { view: result.envelope.data, isSignedIn, addresses };
};
