import { loadOptional } from '#lib/server/load.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const partnerships = await loadOptional<PartnershipSummary[]>(event, '/partnerships', []);
  return {
    partners: partnerships.map((partnership) => ({
      id: partnership.id,
      name: partnership.partner_name,
    })),
  };
};
