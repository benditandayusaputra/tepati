import { redirect } from '@sveltejs/kit';
import { BUYER_ORDERS, isJastiper } from '#lib/server/jastip.ts';
import type { PageServerLoad } from './$types';

const TEMPORARY = 307;

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  redirect(TEMPORARY, isJastiper(organization) ? '/app/jastip/sesi' : BUYER_ORDERS);
};
