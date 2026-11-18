<script lang="ts">
  import {
    axisOf,
    chartTable,
    columnsOf,
    columnSummary,
    sumOf,
    type ChartPoint,
  } from '#lib/domain/grafik.ts';
  import type { Snippet } from 'svelte';
  import KartuGrafik from './KartuGrafik.svelte';

  interface Props {
    title: string;
    points: ChartPoint[];
    formatValue: (value: number) => string;
    labelHeader: string;
    valueHeader: string;
    emptyMessage: string;
    headingLevel?: 2 | 3;
    controls?: Snippet;
  }

  let {
    title,
    points,
    formatValue,
    labelHeader,
    valueHeader,
    emptyMessage,
    headingLevel = 2,
    controls,
  }: Props = $props();

  const COLUMN_RADIUS = 3;
  const FULL_HEIGHT = 100;
  const GUTTER_PADDING = 1;

  let values = $derived(points.map((point) => point.value));
  let axis = $derived(axisOf(values));
  let columns = $derived(columnsOf(points, axis));
  let table = $derived(chartTable(points, { label: labelHeader, value: valueHeader }));
  let total = $derived(sumOf(values));
  let summary = $derived(columnSummary(title, points, formatValue(total)));
  let gutter = $derived(
    Math.max(...axis.ticks.map((tick) => formatValue(tick.value).length)) + GUTTER_PADDING,
  );
  let isEmpty = $derived(points.every((point) => point.value === 0));
</script>

<KartuGrafik
  {title}
  {headingLevel}
  columns={table.columns}
  rows={table.rows}
  {isEmpty}
  {emptyMessage}
  {controls}
>
  <div
    role="img"
    aria-label={summary}
    class="grid flex-1 grid-cols-[auto_minmax(0,1fr)] grid-rows-[minmax(12rem,1fr)_auto] gap-x-2 tablet:grid-rows-[minmax(14rem,1fr)_auto]"
  >
    <div class="relative h-full text-[13px] angka" style:width="{gutter}ch">
      {#each axis.ticks as tick (tick.value)}
        <span
          class="absolute right-0 -translate-y-1/2 text-[13px] leading-[18px] text-tinta-redup angka"
          style:top="{FULL_HEIGHT - tick.percent}%"
        >
          {formatValue(tick.value)}
        </span>
      {/each}
    </div>
    <div class="relative h-full">
      <svg class="absolute inset-0 h-full w-full overflow-visible">
        {#each axis.ticks as tick (tick.value)}
          <line
            x1="0"
            x2="100%"
            y1="{FULL_HEIGHT - tick.percent}%"
            y2="{FULL_HEIGHT - tick.percent}%"
            class={tick.value === 0 ? 'stroke-garis-isian' : 'stroke-garis-tipis'}
          />
        {/each}
        {#each points as point, index (point.key)}
          {@const column = columns[index]}
          {#if column && column.height > 0}
            <rect
              x="{column.left}%"
              y="{column.top}%"
              width="{column.width}%"
              height="{column.height}%"
              rx={COLUMN_RADIUS}
              class={point.value < 0 ? 'fill-cap-merah' : 'fill-karbon'}
            >
              <title>{point.label}: {point.valueLabel}</title>
            </rect>
          {/if}
        {/each}
      </svg>
    </div>
    <div
      class="col-start-2 mt-1 grid"
      style:grid-template-columns="repeat({points.length}, minmax(0, 1fr))"
    >
      {#each points as point (point.key)}
        <span
          class="flex justify-center text-[13px] leading-[18px] whitespace-nowrap text-tinta-redup"
        >
          {point.tick}
        </span>
      {/each}
    </div>
  </div>
</KartuGrafik>
