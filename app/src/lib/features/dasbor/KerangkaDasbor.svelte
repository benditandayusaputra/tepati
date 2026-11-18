<script lang="ts">
  import Kerangka from '#lib/ui/Kerangka.svelte';
  import { LABELS } from './labels';

  const ROWS = 3;
</script>

<div class="desktop:col-span-2 desktop:row-start-1">
  <Kerangka shape="kpi" label={LABELS.loading} />
</div>
<div class="desktop:col-start-1 desktop:row-start-2"><Kerangka shape="grafik" /></div>
<div class="desktop:col-span-2"><Kerangka shape="baris" lines={ROWS} /></div>
