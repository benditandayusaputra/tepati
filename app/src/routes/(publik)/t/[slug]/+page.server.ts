import { loadData } from '#lib/server/load.ts';
import type { PublicStoreProfile, PublicStoreStatus } from '#lib/features/publik/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const slug = encodeURIComponent(event.params.slug);
  const [profile, store] = await Promise.all([
    loadData<PublicStoreProfile>(event, `/public/stores/${slug}`),
    loadData<PublicStoreStatus>(event, `/public/stores/${slug}/status`),
  ]);
  return { profile, store };
};
