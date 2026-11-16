import { loadData } from '#lib/server/load.ts';
import type { PartnershipDetail } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  partnership: await loadData<PartnershipDetail>(
    event,
    `/partnerships/${encodeURIComponent(event.params.id)}`,
  ),
});
