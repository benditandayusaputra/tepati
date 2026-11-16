import { loadCategories } from '#lib/server/regions.ts';
import { loadData } from '#lib/server/load.ts';
import type { Product } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  product: await loadData<Product>(event, `/products/${encodeURIComponent(event.params.id)}`),
  categories: await loadCategories(event),
});
