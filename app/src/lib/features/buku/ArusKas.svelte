<script lang="ts">
  import BarisLaporan from './BarisLaporan.svelte';
  import { activityRows, closingRows } from './arus-kas';
  import { ACTIVITY_LABELS, ACTIVITY_TOTALS } from './labels-laporan';
  import type { CashFlow } from './types-laporan';

  interface Props {
    flow: CashFlow;
  }

  let { flow }: Props = $props();
</script>

<section
  aria-labelledby="arus-kas"
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
>
  <h2 id="arus-kas" class="text-judul-kartu font-bold">Laporan Arus Kas</h2>
  {#each flow.activities as activity (activity.kind)}
    <h3 class="font-bold">{ACTIVITY_LABELS[activity.kind]}</h3>
    {#if activity.items.length === 0}
      <p class="text-kecil text-tinta-redup">Tidak ada arus kas.</p>
    {/if}
    <BarisLaporan
      rows={activityRows(activity)}
      total={{ label: ACTIVITY_TOTALS[activity.kind], amount: activity.total }}
    />
  {/each}
  <BarisLaporan
    rows={closingRows(flow)}
    total={{ label: 'Kas dan bank akhir periode', amount: flow.ending }}
  />
</section>
