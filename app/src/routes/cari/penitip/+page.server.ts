import { loadCategories } from '#lib/server/regions.ts';
import { loadData } from '#lib/server/load.ts';
import { forwardedQuery } from '#lib/features/cari/search.ts';
import type { ConsignorResult } from '#lib/features/cari/types.ts';
import type { PageServerLoad } from './$types';

const FORWARDED = [
  'q',
  'radius',
  'kategori',
  'halal',
  'izin_edar',
  'asal',
  'kota',
  'lat',
  'lng',
  'cursor',
];

export const load: PageServerLoad = async (event) => {
  const query = forwardedQuery(event.url, FORWARDED);
  const [result, categories] = await Promise.all([
    loadData<ConsignorResult>(event, `/public/directory/consignors?${query}`),
    loadCategories(event),
  ]);
  return { result, categories, filters: Object.fromEntries(event.url.searchParams) };
};
