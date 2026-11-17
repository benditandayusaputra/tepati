import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import type { Asset } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  return { assets: await loadData<Asset[]>(event, '/ledger/assets') };
};
