<script lang="ts">
  import Ikon from './Ikon.svelte';
  import IkonTile from './IkonTile.svelte';
  import type { TileTone } from './types';
  import Tombol from './Tombol.svelte';
  import type { IconName } from './ikon';

  interface Props {
    icon: IconName;
    tone?: TileTone;
    title: string;
    detail: string;
    countdown: string;
    isUrgent?: boolean;
    actionLabel: string;
    actionHref: string;
    isSecondaryAction?: boolean;
  }

  let {
    icon,
    tone = 'umum',
    title,
    detail,
    countdown,
    isUrgent = false,
    actionLabel,
    actionHref,
    isSecondaryAction = false,
  }: Props = $props();
</script>

<article class="flex items-center gap-3 rounded-kontrol bg-lembar p-3.5">
  <span class="self-start"><IkonTile name={icon} {tone} /></span>
  <div class="min-w-0 flex-1">
    <h3 class="text-isi leading-[22px] font-bold">{title}</h3>
    <p class="mt-0.5 text-kecil font-normal text-tinta-redup">{detail}</p>
    <p
      class="mt-1.5 flex items-center gap-1.5 text-[13px] leading-[18px] {isUrgent
        ? 'font-semibold text-cap-kuning'
        : 'text-tinta-redup'}"
    >
      <Ikon name="jam" size={14} strokeWidth={2} />{countdown}
    </p>
  </div>
  <Tombol href={actionHref} variant={isSecondaryAction ? 'garis' : 'utama'} class="flex-none">
    {actionLabel}
  </Tombol>
</article>
