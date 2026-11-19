<script lang="ts">
  import type { Axis, ChartPoint } from '#lib/domain/grafik.ts';
  import type { Snippet } from 'svelte';

  interface Props {
    axis: Axis;
    points: ChartPoint[];
    formatValue: (value: number) => string;
    summary: string;
    children: Snippet;
  }

  let { axis, points, formatValue, summary, children }: Props = $props();

  const FULL_HEIGHT = 100;
  const GUTTER_PADDING = 1;

  let gutter = $derived(
    Math.max(...axis.ticks.map((tick) => formatValue(tick.value).length)) + GUTTER_PADDING,
  );
</script>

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
    <svg class="absolute inset-0 h-full w-full overflow-visible" aria-hidden="true">
      {#each axis.ticks as tick (tick.value)}
        <line
          x1="0"
          x2="100%"
          y1="{FULL_HEIGHT - tick.percent}%"
          y2="{FULL_HEIGHT - tick.percent}%"
          class={tick.value === 0 ? 'stroke-garis-isian' : 'stroke-garis-tipis'}
        />
      {/each}
    </svg>
    {@render children()}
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
