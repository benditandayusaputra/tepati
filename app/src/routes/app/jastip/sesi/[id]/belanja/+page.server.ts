import type { ShoppingView } from '#lib/features/jastip/types.ts';
import { jastiperZone } from '#lib/server/jastip.ts';
import { loadData } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { organization } = await event.parent();
  jastiperZone(organization);
  const id = encodeURIComponent(event.params.id);
  return { shopping: await loadData<ShoppingView>(event, `/jastip/sessions/${id}/shopping`) };
};
