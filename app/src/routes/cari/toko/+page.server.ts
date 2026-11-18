import { loadCategories } from '#lib/server/regions.ts';
import { loadData } from '#lib/server/load.ts';
import { forwardedQuery } from '#lib/features/cari/search.ts';
import type { StoreResult } from '#lib/features/cari/types.ts';
import type { PageServerLoad } from './$types';

const FORWARDED = [
  'q',
  'radius',
  'kategori',
  'jenis',
  'model',
  'asal',
  'kota',
  'lat',
  'lng',
  'cursor',
];

export const load: PageServerLoad = async (event) => {
  const query = forwardedQuery(event.url, FORWARDED);
  const [result, categories] = await Promise.all([
    loadData<StoreResult>(event, `/public/directory/stores?${query}`),
    loadCategories(event),
  ]);
  return { result, categories, filters: Object.fromEntries(event.url.searchParams) };
};
