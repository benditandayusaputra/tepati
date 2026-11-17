import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import type { ProductCost } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  return { products: await loadData<ProductCost[]>(event, '/ledger/products') };
};
