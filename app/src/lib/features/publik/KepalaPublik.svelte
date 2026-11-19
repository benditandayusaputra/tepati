<script lang="ts">
  import { page } from '$app/state';
  import { homeHrefOf } from '#lib/features/cari/search.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TombolKembali from '#lib/ui/TombolKembali.svelte';
  import type { Snippet } from 'svelte';

  interface Props {
    isSignedIn: boolean;
    below?: Snippet;
  }

  let { isSignedIn, below }: Props = $props();
  let loginHref = $derived(`/masuk?ke=${encodeURIComponent(page.url.pathname + page.url.search)}`);
</script>

<div class="sticky top-0 z-20 border-b border-garis-tipis bg-kanvas">
  <header class="wadah flex flex-wrap items-center justify-between gap-3 py-3">
    <div class="flex items-center gap-1">
      <TombolKembali fallbackHref={homeHrefOf(isSignedIn)} />
      <Merek href="/" />
    </div>
    <nav aria-label="Akun" class="flex items-center gap-4 text-[15px] font-semibold">
      {#if isSignedIn}
        <Tombol href="/app"><Ikon name="beranda" size={18} />Dashboard</Tombol>
      {:else}
        <a href={loginHref} class="text-tinta no-underline">Masuk</a>
        <Tombol href="/daftar">Daftar</Tombol>
      {/if}
    </nav>
  </header>
  {@render below?.()}
</div>
