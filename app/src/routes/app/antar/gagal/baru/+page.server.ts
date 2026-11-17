import { redirect } from '@sveltejs/kit';
import { loadData } from '#lib/server/load.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const partnershipID = event.url.searchParams.get('mitra');
  if (!partnershipID) redirect(303, '/app/antar');
  const partnerships = await loadData<PartnershipSummary[]>(event, '/partnerships');
  const partnership = partnerships.find((item) => item.id === partnershipID);
  if (!partnership) redirect(303, '/app/antar');
  return { partnership, planID: event.url.searchParams.get('rencana') };
};
