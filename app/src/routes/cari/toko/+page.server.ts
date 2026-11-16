import { loadCategories } from '#lib/server/regions.ts';
import { loadData } from '#lib/server/load.ts';
import type { DirectoryResult } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

const FORWARDED = ['q', 'radius', 'kategori', 'asal', 'kota', 'lat', 'lng', 'cursor'] as const;

export const load: PageServerLoad = async (event) => {
  const query = new URLSearchParams();
  for (const name of FORWARDED) {
    const value = event.url.searchParams.get(name);
    if (value) query.set(name, value);
  }
  const [result, categories] = await Promise.all([
    loadData<DirectoryResult>(event, `/public/directory/stores?${query.toString()}`),
    loadCategories(event),
  ]);
  return {
    result,
    categories,
    isSignedIn: Boolean(event.locals.user),
    filters: Object.fromEntries(
      FORWARDED.map((name) => [name, event.url.searchParams.get(name) ?? '']),
    ),
  };
};
