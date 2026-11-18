<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { NotificationStream } from './stream.svelte';

  const stream = new NotificationStream();

  $effect(() => stream.start());
</script>

<a
  href="/app/pemberitahuan"
  class="relative inline-flex min-h-11 min-w-11 items-center justify-center rounded-kontrol no-underline hover:bg-karbon-lembut"
  aria-label={stream.unread > 0 ? `Pemberitahuan, ${stream.unread} belum dibaca` : 'Pemberitahuan'}
>
  <Ikon name="lonceng" />
  {#if stream.unread > 0}
    <span
      class="absolute top-1 right-1 min-w-5 rounded-full bg-cap-merah px-1 text-center text-[12px] leading-5 font-bold text-putih"
    >
      {stream.unread}
    </span>
  {/if}
</a>

{#if stream.urgent}
  <div
    role="alert"
    class="fixed inset-x-3 bottom-24 z-30 flex flex-wrap items-center justify-between gap-3 rounded-kartu bg-cap-merah px-4 py-3 text-putih shadow-lembar laptop:right-8 laptop:bottom-6 laptop:left-[296px]"
  >
    <span class="font-bold">{stream.urgent.title}</span>
    <span class="flex gap-2">
      <Tombol href={stream.urgent.link} variant="garis">Lihat</Tombol>
      <Tombol variant="garis" onclick={() => stream.dismiss()}>Tutup</Tombol>
    </span>
  </div>
{/if}
