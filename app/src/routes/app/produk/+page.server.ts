import { redirect } from '@sveltejs/kit';
import { loadData } from '#lib/server/load.ts';
import type { Product } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  if (organization?.type !== 'CONSIGNOR') redirect(303, '/app');
  return { products: await loadData<Product[]>(event, '/products?archived=1') };
};
