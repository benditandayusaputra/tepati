<script lang="ts">
  import BatasDana from './BatasDana.svelte';
  import DaftarSaran from './DaftarSaran.svelte';
  import GrafikHarian from './GrafikHarian.svelte';
  import GridKpi from './GridKpi.svelte';
  import { jastiperKpis } from './kpi';
  import { LABELS } from './labels';
  import { JASTIPER_METRICS } from './metrik';
  import SesiBerjalan from './SesiBerjalan.svelte';
  import type { JastiperSummary } from './types';

  interface Props {
    dashboard: JastiperSummary;
  }

  let { dashboard }: Props = $props();
</script>

<GridKpi period={dashboard.period} items={jastiperKpis(dashboard)} />
<div class="desktop:col-start-1 desktop:row-span-2 desktop:row-start-2">
  <GrafikHarian
    days={dashboard.daily}
    metrics={JASTIPER_METRICS}
    emptyMessage={LABELS.emptyJastiperDaily}
  />
</div>
<div class="desktop:col-start-2 desktop:row-start-3">
  <SesiBerjalan sessions={dashboard.sessions} timezone={dashboard.timezone} />
</div>
<div class="desktop:col-span-2"><BatasDana summary={dashboard} /></div>
<DaftarSaran
  insights={dashboard.insights}
  role="jastiper"
  timezone={dashboard.timezone}
  emptyMessage={LABELS.emptyJastiperSaran}
/>
