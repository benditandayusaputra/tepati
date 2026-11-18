import { loadData } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { journalWorkbook } from '#lib/features/buku/ekspor-buku.ts';
import { periodQuery } from '#lib/features/buku/period.ts';
import type { Book, EntriesPage } from '#lib/features/buku/types.ts';
import { toXlsx, XLSX_TYPE } from '#lib/domain/xlsx.ts';
import type { RequestHandler } from './$types';

const EXPORT_LIMIT = 5000;

export const GET: RequestHandler = async (event) => {
  const book = activeBook(await loadData<Book>(event, '/ledger/book'));
  const period = periodFor(event, book);
  const query = encodeURIComponent(event.url.searchParams.get('q') ?? '');
  const entries = await loadData<EntriesPage>(
    event,
    `/ledger/entries?${periodQuery(period)}&q=${query}&size=${EXPORT_LIMIT}`,
  );
  const workbook = journalWorkbook(entries.entries, {
    businessName: book.name,
    period,
    today: book.today,
  });
  return new Response(toXlsx(workbook), {
    headers: {
      'content-type': XLSX_TYPE,
      'content-disposition': `attachment; filename="jurnal-umum-${period.from}-${period.to}.xlsx"`,
    },
  });
};
