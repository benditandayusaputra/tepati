import { loadData } from '#lib/server/load.ts';
import type { PublicJastiperProfile } from '#lib/features/publik/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  profile: await loadData<PublicJastiperProfile>(
    event,
    `/public/jastipers/${encodeURIComponent(event.params.slug)}`,
  ),
});
