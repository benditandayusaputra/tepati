<script lang="ts">
  import { lineShapeOf } from '#lib/domain/grafik-bentuk.ts';
  import { axisOf, chartTable, columnSummary, sumOf, type ChartPoint } from '#lib/domain/grafik.ts';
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

  const LINE_WIDTH = 2.5;

  let values = $derived(points.map((point) => point.value));
  let axis = $derived(axisOf(values));
  let shape = $derived(lineShapeOf(points, axis));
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
    <svg
      viewBox="0 0 100 100"
      preserveAspectRatio="none"
      class="absolute inset-0 h-full w-full overflow-visible"
      aria-hidden="true"
    >
      <path d={shape.area} class="fill-karbon/15" />
      <path
        d={shape.line}
        fill="none"
        stroke-width={LINE_WIDTH}
        stroke-linejoin="round"
        stroke-linecap="round"
        vector-effect="non-scaling-stroke"
        class="stroke-karbon"
      />
    </svg>
    {#each shape.dots as dot (dot.key)}
      <span
        aria-hidden="true"
        class="absolute size-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-karbon bg-lembar"
        style:left="{dot.x}%"
        style:top="{dot.y}%"
      ></span>
    {/each}
  </BidangGrafik>
</KartuGrafik>
