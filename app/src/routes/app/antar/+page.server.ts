import { loadData, loadOptional } from '#lib/server/load.ts';
import type { DeliveryPlan } from '#lib/features/antar/types.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  partnerships: await loadData<PartnershipSummary[]>(event, '/partnerships'),
  plans: await loadOptional<DeliveryPlan[]>(event, '/delivery-plans', []),
});
