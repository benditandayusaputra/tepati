import { loadData } from '#lib/server/load.ts';
import type { PublicConsignorProfile } from '#lib/features/publik/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  profile: await loadData<PublicConsignorProfile>(
    event,
    `/public/consignors/${encodeURIComponent(event.params.slug)}`,
  ),
});
