import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import type { Movements } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  const id = encodeURIComponent(event.params.id);
  return { movements: await loadData<Movements>(event, `/ledger/materials/${id}/movements`) };
};
