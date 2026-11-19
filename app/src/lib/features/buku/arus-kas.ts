import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { CashFlow } from './types-laporan';

export function cashFlowSentence(flow: CashFlow): string {
  if (flow.net_change === 0) return 'Kas dan bank tidak berubah pada periode ini.';
  const direction = flow.net_change > 0 ? 'bertambah' : 'berkurang';
  return `Kas dan bank ${direction} ${formatRupiah(Math.abs(flow.net_change))} pada periode ini.`;
}
