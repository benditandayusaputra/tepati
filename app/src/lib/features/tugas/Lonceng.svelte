<script lang="ts">
  import PratinjauPemberitahuan from '#lib/features/pemberitahuan/PratinjauPemberitahuan.svelte';
  import type { NotificationPreview } from '#lib/features/pemberitahuan/preview.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { NotificationStream } from './stream.svelte';

  interface Props {
    preview: NotificationPreview;
    isCurrent: boolean;
    stream: NotificationStream;
  }

  let { preview, isCurrent, stream }: Props = $props();
  const uid = $props.id();
  const panelID = `${uid}-pemberitahuan`;
  let isOpen = $state(false);
  let unread = $derived(stream.unread || preview.unread);
</script>

<button
  type="button"
  popovertarget={panelID}
  aria-controls={panelID}
  aria-expanded={isOpen}
  aria-current={isCurrent ? 'page' : undefined}
  aria-label={unread > 0 ? `Pemberitahuan, ${unread} belum dibaca` : 'Pemberitahuan'}
  class="relative inline-flex min-h-11 min-w-11 items-center justify-center rounded-kontrol {isCurrent
    ? 'bg-karbon-lembut text-karbon'
    : 'hover:bg-karbon-lembut'}"
>
  <Ikon name="lonceng" />
  {#if unread > 0}
    <span
      class="absolute top-1 right-1 min-w-5 rounded-full bg-cap-merah px-1 text-center text-[12px] leading-5 font-bold text-putih"
    >
      {unread}
    </span>
  {/if}
</button>
<PratinjauPemberitahuan id={panelID} items={preview.items} {unread} bind:isOpen />
