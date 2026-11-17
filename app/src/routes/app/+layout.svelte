<script lang="ts">
  import type { Snippet } from 'svelte';
  import { page } from '$app/state';
  import { NAVIGATION } from '#lib/features/navigasi/roles.ts';
  import AjakanPasang from '#lib/features/pwa/AjakanPasang.svelte';
  import Lonceng from '#lib/features/tugas/Lonceng.svelte';
  import { provideOutbox } from '#lib/offline/outbox.svelte.ts';
  import Merek from '#lib/ui/Merek.svelte';
  import NavAplikasi from '#lib/ui/NavAplikasi.svelte';
  import type { LayoutData } from './$types';

  let { data, children }: { data: LayoutData; children: Snippet } = $props();
  const outbox = provideOutbox();

  $effect(() => {
    void outbox.load().then(() => outbox.flush());
    const flush = () => void outbox.flush();
    window.addEventListener('online', flush);
    return () => window.removeEventListener('online', flush);
  });
</script>

<div class="min-h-dvh pb-24 laptop:pb-0 laptop:pl-60">
  <header
    class="flex items-center justify-between gap-4 px-4 pt-5 laptop:px-[clamp(16px,3vw,40px)] laptop:pt-7"
  >
    <Merek href="/app" />
    <nav aria-label="Pintasan" class="flex items-center gap-1">
      {#if outbox.waiting > 0}
        <a
          href="/app/antrean"
          class="inline-flex min-h-11 items-center rounded-kontrol px-3 text-kecil font-semibold no-underline hover:bg-karbon-lembut"
          >Antrean {outbox.waiting}</a
        >
      {/if}
      <a
        href="/app/tugas"
        class="inline-flex min-h-11 items-center rounded-kontrol px-3 text-kecil font-semibold no-underline hover:bg-karbon-lembut"
        >Tugas</a
      >
      <Lonceng />
    </nav>
  </header>
  <main
    class="mx-auto max-w-[1120px] px-4 py-5 laptop:px-[clamp(16px,3vw,40px)] laptop:py-[clamp(16px,3vw,28px)]"
  >
    <AjakanPasang />
    {@render children()}
  </main>
</div>
<NavAplikasi label="Navigasi utama" items={NAVIGATION[data.role]} pathname={page.url.pathname} />
