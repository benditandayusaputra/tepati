<script lang="ts">
  import {
    stackSegmentsOf,
    stackSummary,
    stackTable,
    type StackBar,
  } from '#lib/domain/grafik-bentuk.ts';
  import KartuGrafik from './KartuGrafik.svelte';
  import { CHART_FILL } from './warna-grafik';

  interface Props {
    title: string;
    bars: StackBar[];
    labelHeader: string;
    valueHeader: string;
    emptyMessage: string;
    headingLevel?: 2 | 3;
  }

  let { title, bars, labelHeader, valueHeader, emptyMessage, headingLevel = 2 }: Props = $props();

  let segments = $derived(stackSegmentsOf(bars));
  let table = $derived(stackTable(bars, { label: labelHeader, value: valueHeader }));
  let isEmpty = $derived(bars.every((bar) => bar.slices.every((slice) => slice.value === 0)));
</script>

<KartuGrafik
  {title}
  {headingLevel}
  columns={table.columns}
  rows={table.rows}
  {isEmpty}
  {emptyMessage}
>
  <div role="img" aria-label={stackSummary(title, bars)} class="flex flex-col gap-4">
    {#each bars as bar, index (bar.key)}
      <div class="flex flex-col gap-1.5">
        <div class="flex items-baseline justify-between gap-3">
          <span class="font-semibold">{bar.label}</span>
          <span class="font-semibold angka">{bar.valueLabel}</span>
        </div>
        <div class="flex h-4 w-full gap-0.5 overflow-hidden rounded-full bg-garis-tipis">
          {#each segments[index] ?? [] as segment (segment.key)}
            {#if segment.width > 0}
              <span class="h-full {CHART_FILL[segment.tone]}" style:width="{segment.width}%"></span>
            {/if}
          {/each}
        </div>
        <ul class="flex flex-wrap gap-x-4 gap-y-1 text-kecil">
          {#each bar.slices as slice (slice.key)}
            <li class="flex items-center gap-1.5">
              <span class="size-2.5 flex-none rounded-full {CHART_FILL[slice.tone]}"></span>
              <span class="text-tinta-redup">{slice.label}</span>
              <span class="font-semibold angka">{slice.valueLabel}</span>
            </li>
          {/each}
        </ul>
      </div>
    {/each}
  </div>
</KartuGrafik>
