<script lang="ts">
  import type { KpiTone } from './types';

  interface Props {
    label: string;
    tone?: KpiTone;
  }

  let { label, tone = 'umum' }: Props = $props();

  const TONES: Record<KpiTone, string> = {
    umum: 'bg-karbon-lembut text-karbon',
    peringatan: 'border border-cap-kuning bg-lembar text-cap-kuning',
    bahaya: 'border border-cap-merah bg-lembar text-cap-merah',
  };
</script>

<span
  class="inline-flex w-fit items-center rounded-cap px-2 text-[13px] leading-[18px] font-semibold {TONES[
    tone
  ]}">{label}</span
>
