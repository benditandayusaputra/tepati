<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import GrafikBatang from '#lib/ui/GrafikBatang.svelte';
  import GrafikKolom from '#lib/ui/GrafikKolom.svelte';
  import GrafikTumpuk from '#lib/ui/GrafikTumpuk.svelte';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import { expensePoints, incomePoints, positionBars } from './grafik-keuangan';
  import { SUMMARY_LABELS as S } from './labels-keuangan';
  import type { Statements } from './types';
  import type { CashFlow } from './types-laporan';

  interface Props {
    statements: Statements;
    previous: Statements | null;
    flow: CashFlow;
    previousFlow: CashFlow | null;
  }

  let { statements, previous, flow, previousFlow }: Props = $props();
  let income = $derived(statements.income);
  let isLoss = $derived(income.net_profit < 0);

  function previousCaption(amount: number | undefined): string | undefined {
    return amount === undefined ? undefined : `${S.previous} ${formatRupiah(amount)}`;
  }
</script>

<dl class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 desktop:grid-cols-4">
  <KartuKpi
    label={S.revenue}
    value={formatRupiah(income.total_revenue)}
    caption={previousCaption(previous?.income.total_revenue)}
    icon="grafik"
  />
  <KartuKpi
    label={S.netProfit}
    value={formatRupiah(income.net_profit)}
    caption={isLoss ? S.loss : previousCaption(previous?.income.net_profit)}
    tone={isLoss ? 'bahaya' : 'umum'}
    icon="dompet"
    accent={isLoss ? 'masalah' : 'untung'}
  />
  <KartuKpi
    label={S.totalAssets}
    value={formatRupiah(statements.position.total_assets)}
    caption={previousCaption(previous?.position.total_assets)}
    icon="pembukuan"
    accent="jastip"
  />
  <KartuKpi
    label={S.cash}
    value={formatRupiah(flow.ending)}
    caption={previousCaption(previousFlow?.ending)}
    icon="buku"
  />
</dl>

<div class="grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-2 print:hidden">
  <GrafikKolom
    title={S.incomeChart}
    points={incomePoints(income)}
    formatValue={formatRupiah}
    labelHeader={S.itemHeader}
    valueHeader={S.amountHeader}
    emptyMessage={S.incomeEmpty}
  />
  <GrafikTumpuk
    title={S.positionChart}
    bars={positionBars(statements.position)}
    labelHeader={S.itemHeader}
    valueHeader={S.amountHeader}
    emptyMessage={S.positionEmpty}
  />
  <div class="laptop:col-span-2">
    <GrafikBatang
      title={S.expenseChart}
      points={expensePoints(income.expenses)}
      labelHeader={S.itemHeader}
      valueHeader={S.amountHeader}
      emptyMessage={S.expenseEmpty}
    />
  </div>
</div>
