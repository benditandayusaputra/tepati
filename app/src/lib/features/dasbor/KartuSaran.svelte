<script lang="ts">
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Advice, InsightLevel } from './types';

  interface Props {
    advice: Advice;
  }

  let { advice }: Props = $props();

  const EDGE: Record<InsightLevel, string> = {
    HIGH: 'border-cap-merah',
    MEDIUM: 'border-cap-kuning',
    LOW: 'border-karbon',
  };
  const BADGE: Record<InsightLevel, string> = {
    HIGH: 'border-cap-merah text-cap-merah',
    MEDIUM: 'border-cap-kuning text-cap-kuning',
    LOW: 'border-karbon text-karbon',
  };
</script>

<article
  class="flex h-full flex-col gap-2 rounded-kontrol border-l-4 bg-lembar p-4 {EDGE[advice.level]}"
>
  <p
    class="w-fit rounded-cap border-[1.5px] px-2 text-[13px] leading-[18px] font-bold {BADGE[
      advice.level
    ]}"
  >
    {advice.levelLabel}
  </p>
  <h3 class="text-isi font-bold">{advice.title}</h3>
  <p class="text-kecil text-tinta-redup">{advice.body}</p>
  <Tombol href={advice.href} variant="garis" class="mt-auto self-start">
    {advice.actionLabel}<span class="sr-only">: {advice.title}</span>
  </Tombol>
</article>
