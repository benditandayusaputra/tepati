<script lang="ts">
  import './ilustrasi/animasi.css';
  import type { Snippet } from 'svelte';
  import Ikon from './Ikon.svelte';
  import type { IconName } from './ikon';
  import Ilustrasi from './Ilustrasi.svelte';
  import type { IllustrationID } from './ilustrasi/index';
  import type { PageTone } from './types';

  interface Props {
    title: string;
    icon: IconName;
    description?: string;
    illustration?: IllustrationID;
    tone?: PageTone;
    actions?: Snippet;
  }

  let { title, icon, description, illustration, tone = 'umum', actions }: Props = $props();

  const TONES: Record<PageTone, { band: string; ink: string }> = {
    umum: { band: 'bg-karbon-lembut', ink: 'text-karbon' },
    jual: { band: 'bg-salinan-jual', ink: 'text-cap-magenta' },
    jastip: { band: 'bg-salinan-jastip', ink: 'text-cap-kuning' },
    hijau: { band: 'bg-hijau-lembut', ink: 'text-cap-hijau' },
  };
</script>

<header
  class="mb-6 grid items-center gap-4 overflow-hidden rounded-panel px-5 py-5 shadow-md shadow-tinta/10 laptop:grid-cols-[minmax(0,1fr)_auto] laptop:px-7 {TONES[
    tone
  ].band}"
>
  <div class="flex min-w-0 items-start gap-4">
    <span
      class="grid size-12 flex-none place-items-center rounded-ikon bg-lembar shadow-md shadow-tinta/15 {TONES[
        tone
      ].ink}"
    >
      <Ikon name={icon} size={26} />
    </span>
    <div class="flex min-w-0 flex-col gap-1">
      <h1 class="text-judul font-extrabold">{title}</h1>
      {#if description}<p class="max-w-[62ch] text-tinta-redup">{description}</p>{/if}
      {#if actions}<div class="mt-2 flex flex-wrap gap-2">{@render actions()}</div>{/if}
    </div>
  </div>
  {#if illustration}
    <div class="hidden w-[220px] laptop:block">
      <Ilustrasi id={illustration} isDecorative />
    </div>
  {/if}
</header>
