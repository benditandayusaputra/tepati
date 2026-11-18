<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import type { JastipSession } from '#lib/features/jastip/types.ts';
  import GrafikDonat from '#lib/ui/GrafikDonat.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import GridKpi from './GridKpi.svelte';
  import { buyerKpis, heldSlices, heldTotalOf } from './kpi';
  import { LABELS } from './labels';
  import PesananBerjalan from './PesananBerjalan.svelte';
  import SesiTerbuka from './SesiTerbuka.svelte';
  import type { BuyerSummary } from './types';

  interface Props {
    dashboard: BuyerSummary | null;
    sessions: JastipSession[];
  }

  let { dashboard, sessions }: Props = $props();
</script>

{#if dashboard}
  <GridKpi period={dashboard.period} items={buyerKpis(dashboard)} />
  <div class="desktop:col-start-1 desktop:row-span-2 desktop:row-start-2">
    <PesananBerjalan orders={dashboard.orders} />
  </div>
  <div class="desktop:col-start-2 desktop:row-start-3">
    <GrafikDonat
      title={LABELS.heldTitle}
      slices={heldSlices(dashboard)}
      totalLabel={LABELS.heldTotal}
      totalValue={formatRupiah(heldTotalOf(dashboard))}
      labelHeader={LABELS.jastiperHeader}
      valueHeader={LABELS.moneyHeader}
      emptyMessage={LABELS.emptyHeld}
    />
  </div>
{:else}
  <div class="desktop:col-start-1 desktop:row-start-2">
    <KeadaanKosong icon="grafik" message={LABELS.unavailable} />
  </div>
{/if}
<SesiTerbuka {sessions} />
