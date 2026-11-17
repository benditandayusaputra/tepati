import { loadData } from '#lib/server/load.ts';
import type { JastipSession, OrderSummary } from '#lib/features/jastip/types.ts';
import type { PageServerLoad } from './$types';

interface Dashboard {
  trust_limit: number;
  trust_held: number;
  is_frozen: boolean;
  sessions: JastipSession[];
}

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  const isJastiper = organization?.type === 'JASTIPER';
  return {
    isJastiper,
    dashboard: isJastiper ? await loadData<Dashboard>(event, '/jastip/dashboard') : null,
    orders: await loadData<OrderSummary[]>(event, '/jastip/my-orders'),
  };
};
