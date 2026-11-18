import { error } from '@sveltejs/kit';
import { movementLines, type StockMovement } from '#lib/domain/stok.ts';
import { agreementProductOf } from '#lib/features/daftar/stok.ts';
import type { Batch, PartnershipDetail } from '#lib/features/titip/types.ts';
import { loadData, loadOptional } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

const NOT_FOUND = 404;

export const load: PageServerLoad = async (event) => {
  const partnershipID = encodeURIComponent(event.params.mitra);
  const productID = encodeURIComponent(event.params.produk);
  const [partnership, movements, batches] = await Promise.all([
    loadData<PartnershipDetail>(event, `/partnerships/${partnershipID}`),
    loadData<StockMovement[]>(event, `/stock/partnerships/${partnershipID}/products/${productID}`),
    loadOptional<Batch[]>(event, `/stock/partnerships/${partnershipID}`, []),
  ]);
  const product = agreementProductOf(partnership, event.params.produk);
  if (!product) error(NOT_FOUND);
  return {
    partnership,
    product,
    lines: movementLines(movements),
    batches: batches.filter((batch) => batch.product_id === event.params.produk),
  };
};
