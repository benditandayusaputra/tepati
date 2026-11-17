import { loadData } from '#lib/server/load.ts';
import type { OrderSummary, PublicSession } from '#lib/features/jastip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) =>
  loadData<{ detail: PublicSession; orders: OrderSummary[] }>(
    event,
    `/jastip/sessions/${encodeURIComponent(event.params.id)}`,
  );
