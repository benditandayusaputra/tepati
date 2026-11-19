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
  import BidangGrafik from './BidangGrafik.svelte';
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

  let values = $derived(points.map((point) => point.value));
  let axis = $derived(axisOf(values));
  let columns = $derived(columnsOf(points, axis));
  let table = $derived(chartTable(points, { label: labelHeader, value: valueHeader }));
  let summary = $derived(columnSummary(title, points, formatValue(sumOf(values))));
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
  <BidangGrafik {axis} {points} {formatValue} {summary}>
    <svg class="absolute inset-0 h-full w-full overflow-visible">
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
  </BidangGrafik>
</KartuGrafik>
