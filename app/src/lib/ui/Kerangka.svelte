<script lang="ts">
  import type { SkeletonShape } from './types';

  const DEFAULT_LINES = 3;

  interface Props {
    shape?: SkeletonShape;
    lines?: number;
    label?: string;
  }

  let { shape = 'teks', lines = DEFAULT_LINES, label = 'Memuat' }: Props = $props();

  const BLOCK: Record<SkeletonShape, string> = {
    teks: 'h-4 rounded-cap',
    kpi: 'h-24 rounded-kontrol',
    grafik: 'h-56 rounded-kartu',
    baris: 'h-14 rounded-kontrol',
  };
  const IS_REPEATED: Record<SkeletonShape, boolean> = {
    teks: true,
    kpi: false,
    grafik: false,
    baris: true,
  };
  const LAST_BLOCK: Record<SkeletonShape, string> = {
    teks: 'w-2/3',
    kpi: '',
    grafik: '',
    baris: '',
  };

  let count = $derived(IS_REPEATED[shape] ? lines : 1);
  let blocks = $derived(Array.from({ length: count }, (_, index) => index));
</script>

<div role="status" class="flex flex-col gap-2">
  <span class="sr-only">{label}</span>
  {#each blocks as index (index)}
    <div
      class="bg-garis-tipis motion-safe:animate-pulse {BLOCK[shape]} {index === count - 1
        ? LAST_BLOCK[shape]
        : ''}"
    ></div>
  {/each}
</div>
