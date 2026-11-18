<script lang="ts">
  import IkonTile from './IkonTile.svelte';
  import type { IconName } from './ikon';
  import type { KpiTone, TileTone } from './types';

  interface Props {
    label: string;
    value: string;
    caption?: string;
    tone?: KpiTone;
    icon?: IconName;
    accent?: TileTone;
  }

  let { label, value, caption, tone = 'umum', icon, accent = 'umum' }: Props = $props();

  const CAPTION: Record<KpiTone, string> = {
    umum: 'text-tinta-redup',
    peringatan: 'font-semibold text-cap-kuning',
    bahaya: 'font-semibold text-cap-merah',
  };

  const ACCENT_EDGE: Record<TileTone, string> = {
    umum: 'border-karbon',
    jastip: 'border-cap-kuning',
    masalah: 'border-cap-magenta',
    untung: 'border-cap-hijau',
  };

  let decoration = $derived(icon ? `border-t-[3px] shadow-lembar ${ACCENT_EDGE[accent]}` : '');
</script>

<div class="flex min-w-0 flex-col gap-1 rounded-kontrol bg-lembar p-3.5 {decoration}">
  {#if icon}
    <dt
      class="mb-1 flex items-start justify-between gap-2 text-[13px] leading-[18px] text-tinta-redup"
    >
      <span class="min-w-0 pt-0.5">{label}</span>
      <IkonTile name={icon} tone={accent} />
    </dt>
  {:else}
    <dt class="text-[13px] leading-[18px] text-tinta-redup">{label}</dt>
  {/if}
  <dd class="text-[17px] leading-6 font-extrabold whitespace-nowrap angka hp:text-judul-kartu">
    {value}
  </dd>
  {#if caption}
    <dd class="text-[13px] leading-[18px] {CAPTION[tone]}">{caption}</dd>
  {/if}
</div>
