import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import type { CostView, Material, ProductCost } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

const DEFAULT_COMMISSION_BPS = 2000;

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  const id = encodeURIComponent(event.params.id);
  const products = await loadData<ProductCost[]>(event, '/ledger/products');
  return {
    product: products.find((product) => product.product_id === event.params.id) ?? null,
    cost: await loadData<CostView>(
      event,
      `/ledger/products/${id}/cost?commission_bps=${DEFAULT_COMMISSION_BPS}`,
    ),
    materials: await loadData<Material[]>(event, '/ledger/materials'),
  };
};
