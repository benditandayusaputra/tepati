<script lang="ts">
  import type { TileTone } from './types';
  import Ikon from './Ikon.svelte';
  import type { IconName } from './ikon';

  interface Props {
    name: IconName;
    tone?: TileTone;
  }

  let { name, tone = 'umum' }: Props = $props();

  const TONES: Record<TileTone, string> = {
    umum: 'bg-karbon-lembut text-karbon',
    jastip: 'bg-salinan-jastip text-cap-kuning',
    masalah: 'bg-salinan-jual text-cap-magenta',
    untung: 'bg-hijau-lembut text-cap-hijau',
  };
</script>

<span class="flex size-10 flex-none items-center justify-center rounded-[11px] {TONES[tone]}">
  <Ikon {name} size={21} />
</span>
