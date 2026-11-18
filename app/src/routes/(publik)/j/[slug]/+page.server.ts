import { loadData } from '#lib/server/load.ts';
import type { PublicJastiper } from '#lib/features/jastip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  profile: await loadData<PublicJastiper>(
    event,
    `/public/jastipers/${encodeURIComponent(event.params.slug)}`,
  ),
});
