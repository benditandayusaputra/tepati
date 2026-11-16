<script lang="ts">
  import type { CopyTone } from './types';
  import type { Snippet } from 'svelte';

  interface Props {
    number: string;
    date: string;
    tone?: CopyTone;
    label: string;
    stamp?: Snippet;
    children: Snippet;
  }

  let { number, date, tone = 'jual', label, stamp, children }: Props = $props();

  const COPY_TONES: Record<CopyTone, string> = {
    jual: 'bg-salinan-jual',
    jastip: 'bg-salinan-jastip',
  };
</script>

<section aria-label={label} class="relative mr-1.5 mb-1.5 max-w-[680px]">
  <div
    aria-hidden="true"
    class="absolute inset-[6px_-6px_-6px_6px] rounded-lembar nota {COPY_TONES[tone]}"
  ></div>
  <div
    class="relative rounded-lembar bg-lembar px-4 pt-[22px] pb-6 font-mono text-[15px] leading-[22px] nota"
  >
    <div class="flex items-start justify-between gap-3 text-[13px] text-tinta-redup">
      <div class="flex flex-col">
        <span class="font-semibold text-tinta">{number}</span>
        <span>{date}</span>
      </div>
      {#if stamp}
        {@render stamp()}
      {/if}
    </div>
    <div class="mt-3 mb-1 border-t-[1.5px] border-dashed border-garis-tipis"></div>
    {@render children()}
  </div>
</section>
