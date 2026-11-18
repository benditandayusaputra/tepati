<script lang="ts">
  import {
    arcsOf,
    sharePercents,
    shareSummary,
    shareTable,
    type ChartTone,
    type DonutSlice,
  } from '#lib/domain/grafik.ts';
  import KartuGrafik from './KartuGrafik.svelte';

  interface Props {
    title: string;
    slices: DonutSlice[];
    totalLabel: string;
    totalValue: string;
    labelHeader: string;
    valueHeader: string;
    emptyMessage: string;
    headingLevel?: 2 | 3;
  }

  let {
    title,
    slices,
    totalLabel,
    totalValue,
    labelHeader,
    valueHeader,
    emptyMessage,
    headingLevel = 2,
  }: Props = $props();

  const DONUT_SIZE = 176;
  const DONUT_THICKNESS = 22;
  const ARC_GAP = 3;
  const LABEL_BASELINE = -5;
  const VALUE_BASELINE = 15;
  const diameter = DONUT_SIZE - DONUT_THICKNESS;
  const radius = diameter / 2;
  const centre = DONUT_SIZE / 2;
  const circumference = Math.PI * diameter;
  const START_ANGLE = -90;
  const viewBox = `0 0 ${DONUT_SIZE} ${DONUT_SIZE}`;
  const arcTransform = `rotate(${START_ANGLE} ${centre} ${centre})`;

  const STROKE: Record<ChartTone, string> = {
    karbon: 'stroke-karbon',
    magenta: 'stroke-cap-magenta',
    kuning: 'stroke-cap-kuning',
    hijau: 'stroke-cap-hijau',
    lembut: 'stroke-karbon-lembut',
  };
  const DOT: Record<ChartTone, string> = {
    karbon: 'bg-karbon',
    magenta: 'bg-cap-magenta',
    kuning: 'bg-cap-kuning',
    hijau: 'bg-cap-hijau',
    lembut: 'bg-karbon-lembut',
  };

  let arcs = $derived(arcsOf(slices, circumference, ARC_GAP));
  let percents = $derived(sharePercents(slices.map((slice) => slice.value)));
  let table = $derived(shareTable(slices, { label: labelHeader, value: valueHeader }));
  let isEmpty = $derived(slices.every((slice) => slice.value === 0));
</script>

<KartuGrafik
  {title}
  {headingLevel}
  columns={table.columns}
  rows={table.rows}
  {isEmpty}
  {emptyMessage}
>
  <div class="@container">
    <div class="flex flex-col items-center gap-5 @lg:flex-row">
      <svg {viewBox} class="size-44 flex-none" role="img" aria-label={shareSummary(title, slices)}>
        <circle
          cx={centre}
          cy={centre}
          r={radius}
          fill="none"
          stroke-width={DONUT_THICKNESS}
          class="stroke-garis-tipis"
        />
        {#each slices as slice, index (slice.key)}
          {@const arc = arcs[index]}
          {#if arc && arc.length > 0}
            <circle
              cx={centre}
              cy={centre}
              r={radius}
              fill="none"
              stroke-width={DONUT_THICKNESS}
              stroke-dasharray="{arc.length} {circumference}"
              stroke-dashoffset={arc.offset}
              transform={arcTransform}
              class={STROKE[slice.tone]}
            />
          {/if}
        {/each}
        <text
          x={centre}
          y={centre + LABEL_BASELINE}
          text-anchor="middle"
          class="fill-tinta-redup text-[13px]">{totalLabel}</text
        >
        <text
          x={centre}
          y={centre + VALUE_BASELINE}
          text-anchor="middle"
          class="fill-tinta font-bold angka">{totalValue}</text
        >
      </svg>
      <ul class="flex w-full min-w-0 flex-col gap-2">
        {#each slices as slice, index (slice.key)}
          <li class="flex items-center gap-2">
            <span class="size-2.5 flex-none rounded-full {DOT[slice.tone]}"></span>
            <span class="min-w-0 flex-1">{slice.label}</span>
            <span class="font-semibold angka">{slice.valueLabel}</span>
            <span class="text-tinta-redup angka">{percents[index]}%</span>
          </li>
        {/each}
      </ul>
    </div>
  </div>
</KartuGrafik>
