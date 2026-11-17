import { loadData } from '#lib/server/load.ts';
import type { PublicProduct } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  view: await loadData<PublicProduct>(
    event,
    `/public/products/${encodeURIComponent(event.params.slug)}/${encodeURIComponent(event.params.sku)}`,
  ),
});
