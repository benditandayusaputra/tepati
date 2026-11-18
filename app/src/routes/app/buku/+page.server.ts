import { loadData } from '#lib/server/load.ts';
import type { BookSummary } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { book } = await event.parent();
  if (!book.is_active) return { summary: null };
  return { summary: await loadData<BookSummary>(event, '/ledger/summary') };
};
