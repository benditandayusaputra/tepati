<script lang="ts">
  import type { KpiTone } from './types';

  interface Props {
    label: string;
    value: string;
    caption?: string;
    tone?: KpiTone;
  }

  let { label, value, caption, tone = 'umum' }: Props = $props();

  const CAPTION: Record<KpiTone, string> = {
    umum: 'text-tinta-redup',
    peringatan: 'font-semibold text-cap-kuning',
    bahaya: 'font-semibold text-cap-merah',
  };
</script>

<div class="flex min-w-0 flex-col gap-1 rounded-kontrol bg-lembar p-3.5">
  <dt class="text-[13px] leading-[18px] text-tinta-redup">{label}</dt>
  <dd class="text-[17px] leading-6 font-extrabold whitespace-nowrap angka hp:text-judul-kartu">
    {value}
  </dd>
  {#if caption}
    <dd class="text-[13px] leading-[18px] {CAPTION[tone]}">{caption}</dd>
  {/if}
</div>
