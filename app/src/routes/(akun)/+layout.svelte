<script lang="ts">
  import type { Snippet } from 'svelte';
  import { page } from '$app/state';
  import PanelAkun from '#lib/features/akun/PanelAkun.svelte';
  import { panelFor } from '#lib/features/akun/panel.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Merek from '#lib/ui/Merek.svelte';

  let { children }: { children: Snippet } = $props();
  let panel = $derived(panelFor(page.url.pathname));
</script>

<div
  class="grid min-h-dvh grid-cols-[minmax(0,1fr)] laptop:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)]"
>
  <div class="flex flex-col gap-8 px-[clamp(20px,5vw,72px)] py-6 laptop:bg-lembar">
    <header class="flex items-center gap-1">
      <a
        href="/"
        aria-label="Kembali ke beranda"
        class="-ml-3 inline-grid min-h-11 min-w-11 place-items-center rounded-kontrol text-tinta no-underline hover:bg-karbon-lembut"
      >
        <Ikon name="kembali" size={24} />
      </a>
      <Merek />
    </header>
    <main
      class="my-auto w-full max-w-[460px] self-center rounded-kartu bg-lembar p-6 hp:p-8 laptop:rounded-none laptop:p-0"
    >
      {@render children()}
    </main>
    <p class="text-center text-kecil text-tinta-redup laptop:text-left">
      <a href="/">Kembali ke beranda</a>
    </p>
  </div>
  <aside
    aria-label="Tentang Tepati"
    class="m-4 hidden flex-col justify-center rounded-panel bg-karbon-lembut p-[clamp(32px,4vw,56px)] laptop:flex"
  >
    <PanelAkun {panel} />
  </aside>
</div>
