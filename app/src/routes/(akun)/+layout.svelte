<script lang="ts">
  import type { Snippet } from 'svelte';
  import { page } from '$app/state';
  import PanelAkun from '#lib/features/akun/PanelAkun.svelte';
  import { panelFor } from '#lib/features/akun/panel.ts';
  import Merek from '#lib/ui/Merek.svelte';

  let { children }: { children: Snippet } = $props();
  let panel = $derived(panelFor(page.url.pathname));
</script>

<div
  class="grid min-h-dvh grid-cols-[minmax(0,1fr)] laptop:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)]"
>
  <div class="flex flex-col gap-8 px-[clamp(20px,5vw,72px)] py-6 laptop:bg-lembar">
    <header><Merek /></header>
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
