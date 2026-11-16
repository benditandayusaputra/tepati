import { callApi } from '#lib/server/api.ts';
import { loadData } from '#lib/server/load.ts';
import type { DropDetail } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const id = encodeURIComponent(event.params.id);
  await callApi(event, { method: 'POST', path: `/drops/${id}/open-receipt`, body: '{}' });
  return { drop: await loadData<DropDetail>(event, `/drops/${id}`) };
};
