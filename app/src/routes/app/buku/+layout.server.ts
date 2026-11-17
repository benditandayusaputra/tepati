import { loadData } from '#lib/server/load.ts';
import type { Book } from '#lib/features/buku/types.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async (event) => ({
  book: await loadData<Book>(event, '/ledger/book'),
});
