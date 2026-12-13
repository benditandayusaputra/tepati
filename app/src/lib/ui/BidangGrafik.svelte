<script lang="ts">
  import {
    pointIndexAt,
    tooltipAnchorOf,
    type Axis,
    type ChartPoint,
    type TooltipAnchor,
  } from '#lib/domain/grafik.ts';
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
  const FULL_WIDTH = 100;
  const HALF_SLOT = 0.5;
  const TOOLTIP_SHIFT: Record<TooltipAnchor, string> = {
    start: 'translate-x-0',
    center: '-translate-x-1/2',
    end: '-translate-x-full',
  };

  let activeIndex: number | null = $state(null);
  let active = $derived(activeIndex === null ? undefined : points[activeIndex]);
  let slot = $derived(FULL_WIDTH / Math.max(1, points.length));

  let gutter = $derived(
    Math.max(...axis.ticks.map((tick) => formatValue(tick.value).length)) + GUTTER_PADDING,
  );

  function highlight(event: PointerEvent & { currentTarget: HTMLDivElement }) {
    const area = event.currentTarget.getBoundingClientRect();
    activeIndex = pointIndexAt((event.clientX - area.left) / area.width, points.length);
  }

  function release(event: PointerEvent) {
    if (event.pointerType === 'mouse') activeIndex = null;
  }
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
  <div
    role="presentation"
    class="relative h-full touch-pan-y"
    onpointermove={highlight}
    onpointerdown={highlight}
    onpointerleave={release}
  >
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
    {#if active && activeIndex !== null}
      <span
        aria-hidden="true"
        class="pointer-events-none absolute inset-y-0 rounded-kontrol bg-karbon/10"
        style:left="{activeIndex * slot}%"
        style:width="{slot}%"
      ></span>
    {/if}
    {@render children()}
    {#if active && activeIndex !== null}
      <div
        aria-hidden="true"
        class="pointer-events-none absolute top-0 z-10 flex flex-col rounded-kontrol bg-tinta px-3 py-2 text-kecil whitespace-nowrap text-lembar shadow-md shadow-tinta/20 {TOOLTIP_SHIFT[
          tooltipAnchorOf(activeIndex, points.length)
        ]}"
        style:left="{(activeIndex + HALF_SLOT) * slot}%"
      >
        <span>{active.label}</span>
        <span class="font-bold angka">{active.valueLabel}</span>
        {#if active.detail}
          <span>{active.detail}</span>
        {/if}
      </div>
    {/if}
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
