import { error } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import type { StoreCalendar } from '#lib/features/jadwal/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const result = await callApi<StoreCalendar>(event, {
    method: 'GET',
    path: `/schedule/stores/${encodeURIComponent(event.params.id)}/calendar`,
  });
  if (result.status !== 200 || !result.envelope.data) error(404, result.envelope.message);
  return { calendar: result.envelope.data };
};
