import type { JastiperOrderRow, RunningOrder } from '#lib/features/jastip/types.ts';
import { BUYER_TIMEZONE, isJastiper } from '#lib/server/jastip.ts';
import { loadData } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

const NO_INCOMING: JastiperOrderRow[] = [];

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  const mine = loadData<RunningOrder[]>(event, '/jastip/my-orders');
  if (!organization || !isJastiper(organization)) {
    return {
      isJastiper: false,
      timezone: organization?.timezone ?? BUYER_TIMEZONE,
      page: mine.then((orders) => ({ incoming: NO_INCOMING, mine: orders })),
    };
  }
  const page = Promise.all([loadData<JastiperOrderRow[]>(event, '/jastip/orders'), mine]).then(
    ([incoming, orders]) => ({ incoming, mine: orders }),
  );
  return { isJastiper: true, timezone: organization.timezone, page };
};
