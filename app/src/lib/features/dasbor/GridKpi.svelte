<script lang="ts">
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import { LABELS } from './labels';
  import { periodLabel } from './series';
  import type { Kpi, Period } from './types';

  interface Props {
    period: Period;
    items: Kpi[];
  }

  let { period, items }: Props = $props();

  const PAIR = 2;
  const id = $props.id();
  const EVEN_COLUMNS = 'desktop:grid-cols-4';
  const ODD_FIRST =
    'desktop:grid-cols-3 [&>:first-child]:col-span-2 desktop:[&>:first-child]:col-span-1';

  let isOdd = $derived(items.length % PAIR === 1);
</script>

<section aria-labelledby="{id}-judul" class="desktop:col-span-2 desktop:row-start-1">
  <div class="flex flex-wrap items-baseline justify-between gap-2">
    <h2 id="{id}-judul" class="text-judul-kartu font-bold">{LABELS.ringkasan}</h2>
    <p class="text-kecil text-tinta-redup">{periodLabel(period)}</p>
  </div>
  <dl class="mt-3 grid grid-cols-2 gap-2.5 {isOdd ? ODD_FIRST : EVEN_COLUMNS}">
    {#each items as item (item.key)}
      <KartuKpi
        label={item.label}
        value={item.value}
        caption={item.caption}
        tone={item.tone}
        icon={item.icon}
        accent={item.accent}
      />
    {/each}
  </dl>
</section>
