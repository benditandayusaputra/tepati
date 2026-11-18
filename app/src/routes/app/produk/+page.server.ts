import { redirect } from '@sveltejs/kit';
import { filtersOf, mapList, withQuery } from '#lib/domain/daftar.ts';
import { PRODUCT_FILTERS } from '#lib/features/daftar/produk.ts';
import { filterProducts } from '#lib/features/daftar/saring.ts';
import type { Product } from '#lib/features/titip/types.ts';
import { loadResult } from '#lib/server/load.ts';
import { loadCategories } from '#lib/server/regions.ts';
import type { PageServerLoad } from './$types';

const ARCHIVED_TOO = '1';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  if (organization?.type !== 'CONSIGNOR') redirect(303, '/app');
  const filters = filtersOf(event.url, PRODUCT_FILTERS);
  const path = withQuery('/products', { archived: ARCHIVED_TOO, q: filters.q ?? '' });
  const products = loadResult<Product[]>(event, path).then((list) =>
    mapList(list, (items) => filterProducts(items, filters)),
  );
  return { filters, categories: await loadCategories(event), products };
};
