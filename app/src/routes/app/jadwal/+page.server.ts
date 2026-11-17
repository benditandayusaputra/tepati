import { redirect } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import { failFrom, sendJson, text } from '#lib/server/forms.ts';
import { weeklyHoursOf } from '#lib/server/schedule-form.ts';
import type { Closure, Receipt, WeeklyHours } from '#lib/features/jadwal/types.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  if (organization?.type !== 'STORE') redirect(303, '/app');
  const [hours, closures, receipts] = await Promise.all([
    callApi<WeeklyHours>(event, { method: 'GET', path: '/schedule/hours' }),
    callApi<Closure[]>(event, { method: 'GET', path: '/schedule/closures' }),
    callApi<Receipt[]>(event, { method: 'GET', path: '/notifications/receipts/closures' }),
  ]);
  return {
    hours: hours.envelope.data ?? { current: [], upcoming: null },
    closures: closures.envelope.data ?? [],
    receipts: receipts.envelope.data ?? [],
    store: organization,
  };
};

export const actions: Actions = {
  hours: async (event) => {
    const days = weeklyHoursOf(await event.request.formData());
    const result = await sendJson(event, {
      method: 'PUT',
      path: '/schedule/hours',
      body: { days },
    });
    if (result.status !== 200) return failFrom(result, {}, 'hours');
    return { savedSection: 'hours' };
  },
  cancel: async (event) => {
    const id = text(await event.request.formData(), 'id');
    const result = await sendJson(event, { method: 'DELETE', path: `/schedule/closures/${id}` });
    if (result.status !== 200) return failFrom(result, {}, 'closures');
    return { savedSection: 'cancel' };
  },
};
