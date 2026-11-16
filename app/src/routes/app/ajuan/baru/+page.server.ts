import { redirect } from '@sveltejs/kit';
import { loadData } from '#lib/server/load.ts';
import type { Product } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  const storeID = event.url.searchParams.get('toko');
  if (organization?.type !== 'CONSIGNOR' || !storeID) redirect(303, '/cari/toko');
  const products = await loadData<Product[]>(event, '/products');
  return {
    products,
    storeID,
    storeName: event.url.searchParams.get('nama') ?? 'toko pilihan Anda',
  };
};
