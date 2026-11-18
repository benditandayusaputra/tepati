<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import DaftarRencana from '#lib/features/antar/DaftarRencana.svelte';
  import type { DeliveryPlan } from '#lib/features/antar/types.ts';
  import { roleOf } from '#lib/features/navigasi/roles.ts';
  import type { PartnershipSummary } from '#lib/features/titip/types.ts';
  import GrafikBatang from '#lib/ui/GrafikBatang.svelte';
  import GrafikDonat from '#lib/ui/GrafikDonat.svelte';
  import DaftarSaran from './DaftarSaran.svelte';
  import GrafikHarian from './GrafikHarian.svelte';
  import GridKpi from './GridKpi.svelte';
  import HitungCepat from './HitungCepat.svelte';
  import { businessKpis } from './kpi';
  import { LABELS } from './labels';
  import { BUSINESS_METRICS } from './metrik';
  import PeringkatMitra from './PeringkatMitra.svelte';
  import type { BusinessDashboard } from './types';
  import { productPoints, quickCountOf, shareSlices } from './usaha';

  interface Props {
    dashboard: BusinessDashboard;
    plans: DeliveryPlan[];
    partnerships: PartnershipSummary[];
  }

  let { dashboard, plans, partnerships }: Props = $props();

  let quickCount = $derived(quickCountOf(partnerships));
  let isPlanAlone = $derived(quickCount.length === 0);
</script>

<div
  class="grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-2 desktop:col-span-2 desktop:row-start-3"
>
  <div class={isPlanAlone ? 'laptop:col-span-2' : ''}><DaftarRencana {plans} /></div>
  <HitungCepat partnerships={quickCount} />
</div>
<GridKpi period={dashboard.period} items={businessKpis(dashboard)} />
<div class="desktop:col-start-1 desktop:row-start-2">
  <GrafikHarian
    days={dashboard.daily}
    metrics={BUSINESS_METRICS[dashboard.side]}
    emptyMessage={LABELS.emptyBusinessDaily}
  />
</div>
<DaftarSaran
  insights={dashboard.insights}
  role={roleOf(dashboard.side)}
  timezone={dashboard.timezone}
  emptyMessage={LABELS.emptyBusinessSaran}
/>
<div class="grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-2 desktop:col-span-2">
  <GrafikBatang
    title={LABELS.topProducts}
    points={productPoints(dashboard)}
    labelHeader={LABELS.productHeader}
    valueHeader={LABELS.grossHeader}
    emptyMessage={LABELS.emptyProducts}
  />
  <GrafikDonat
    title={LABELS.revenueSplit}
    slices={shareSlices(dashboard)}
    totalLabel={LABELS.revenueTotal}
    totalValue={formatRupiah(dashboard.totals.gross_amount)}
    labelHeader={LABELS.partyHeader}
    valueHeader={LABELS.amountHeader}
    emptyMessage={LABELS.emptySplit}
  />
</div>
<PeringkatMitra side={dashboard.side} partners={dashboard.top_partners} />
