import { loadData, loadOptional } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { periodQuery, previousPeriod } from '#lib/features/buku/period.ts';
import type { Statements } from '#lib/features/buku/types.ts';
import type { CashFlow, Notes } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const period = periodFor(event, book);
  const query = periodQuery(period);
  const previous = previousPeriod(period);
  const previousQuery = periodQuery(previous);
  const [statements, cashFlow, notes, previousStatements, previousCashFlow] = await Promise.all([
    loadData<Statements>(event, `/ledger/statements?${query}`),
    loadData<CashFlow>(event, `/ledger/cash-flow?${query}`),
    loadData<Notes>(event, `/ledger/notes?${query}`),
    loadOptional<Statements | null>(event, `/ledger/statements?${previousQuery}`, null),
    loadOptional<CashFlow | null>(event, `/ledger/cash-flow?${previousQuery}`, null),
  ]);
  const hasPrevious = previousStatements !== null && hasActivity(previousStatements);
  return {
    period,
    statements,
    cashFlow,
    notes,
    comparison: hasPrevious
      ? { period: previous, statements: previousStatements, cashFlow: previousCashFlow }
      : null,
  };
};

function hasActivity(statements: Statements): boolean {
  return statements.entry_count > 0 || statements.position.total_assets !== 0;
}
