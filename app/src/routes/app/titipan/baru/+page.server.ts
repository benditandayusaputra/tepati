import { redirect } from '@sveltejs/kit';
import { loadData } from '#lib/server/load.ts';
import type { DropForm } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const partnershipID = event.url.searchParams.get('mitra');
  if (!partnershipID) redirect(303, '/app/mitra');
  return {
    form: await loadData<DropForm>(event, `/drops/form/${encodeURIComponent(partnershipID)}`),
  };
};
