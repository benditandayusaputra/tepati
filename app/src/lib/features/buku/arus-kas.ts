import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { ReportRow } from './types';
import type { CashActivity, CashFlow } from './types-laporan';

export function cashFlowSentence(flow: CashFlow): string {
  if (flow.net_change === 0) return 'Kas dan bank tidak berubah pada periode ini.';
  const direction = flow.net_change > 0 ? 'bertambah' : 'berkurang';
  return `Kas dan bank ${direction} ${formatRupiah(Math.abs(flow.net_change))} pada periode ini.`;
}

export function activityRows(activity: CashActivity): ReportRow[] {
  return activity.items.map((item) => ({ code: '', name: item.label, amount: item.amount }));
}

export function closingRows(flow: CashFlow): ReportRow[] {
  return [
    { code: 'net', name: 'Perubahan kas bersih', amount: flow.net_change },
    { code: 'awal', name: 'Kas dan bank awal periode', amount: flow.beginning },
  ];
}
