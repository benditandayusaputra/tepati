import { redirect } from '@sveltejs/kit';
import { loadData, loadOptional } from '#lib/server/load.ts';
import type { Book, ProductCost } from '#lib/features/buku/types.ts';
import type { Product } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  const storeID = event.url.searchParams.get('toko');
  if (organization?.type !== 'CONSIGNOR' || !storeID) redirect(303, '/cari/toko');
  const products = await loadData<Product[]>(event, '/products');
  const costs = await loadOptional<ProductCost[]>(event, '/ledger/products', []);
  const book = await loadOptional<Book | null>(event, '/ledger/book', null);
  return {
    products,
    unitCosts: Object.fromEntries(costs.map((cost) => [cost.product_id, cost.standard_cost])),
    targetBps: book?.target_margin_bps ?? 0,
    storeID,
    storeName: event.url.searchParams.get('nama') ?? 'toko pilihan Anda',
  };
};
