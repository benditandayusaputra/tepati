<script lang="ts">
  import { chartTable, percentOf, type ChartPoint } from '#lib/domain/grafik.ts';
  import KartuGrafik from './KartuGrafik.svelte';

  interface Props {
    title: string;
    points: ChartPoint[];
    labelHeader: string;
    valueHeader: string;
    emptyMessage: string;
    headingLevel?: 2 | 3;
  }

  let { title, points, labelHeader, valueHeader, emptyMessage, headingLevel = 2 }: Props = $props();

  const BAR_RADIUS = 4;

  let peak = $derived(Math.max(0, ...points.map((point) => point.value)));
  let table = $derived(chartTable(points, { label: labelHeader, value: valueHeader }));
  let rows = $derived(
    table.rows.map((row) => ({ ...row, sortValues: { value: row.sortValues?.value ?? 0 } })),
  );
  let isEmpty = $derived(points.every((point) => point.value === 0));
</script>

<KartuGrafik {title} {headingLevel} columns={table.columns} {rows} {isEmpty} {emptyMessage}>
  <ol aria-label={title} class="flex flex-col gap-3">
    {#each points as point, index (point.key)}
      <li>
        <div class="flex items-center justify-between gap-3">
          <div class="flex min-w-0 items-center gap-2">
            <span aria-hidden="true" class="w-5 flex-none text-tinta-redup angka">{index + 1}</span>
            {#if point.href}
              <a href={point.href} class="inline-flex min-h-11 min-w-11 items-center font-semibold">
                {point.label}
              </a>
            {:else}
              <span class="font-semibold">{point.label}</span>
            {/if}
          </div>
          <span class="font-semibold angka">{point.valueLabel}</span>
        </div>
        {#if point.detail}
          <p class="text-[13px] leading-[18px] text-tinta-redup">{point.detail}</p>
        {/if}
        <svg class="mt-1 h-2 w-full" aria-hidden="true">
          <rect width="100%" height="100%" rx={BAR_RADIUS} class="fill-karbon-lembut" />
          <rect
            width="{percentOf(point.value, peak)}%"
            height="100%"
            rx={BAR_RADIUS}
            class="fill-karbon"
          />
        </svg>
      </li>
    {/each}
  </ol>
</KartuGrafik>
