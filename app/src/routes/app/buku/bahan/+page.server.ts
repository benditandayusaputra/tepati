import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import type { Material } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  return { materials: await loadData<Material[]>(event, '/ledger/materials') };
};
