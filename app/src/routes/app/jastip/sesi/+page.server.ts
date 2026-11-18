import type { JastipDashboard, JastiperSummary } from '#lib/features/jastip/types.ts';
import { jastiperZone } from '#lib/server/jastip.ts';
import { loadData } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  const timezone = jastiperZone(organization);
  const page = Promise.all([
    loadData<JastipDashboard>(event, '/jastip/dashboard'),
    loadData<JastiperSummary>(event, '/jastip/summary'),
  ]).then(([dashboard, summary]) => ({ dashboard, summary }));
  return { timezone, page };
};
