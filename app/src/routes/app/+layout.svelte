<script lang="ts">
  import type { Snippet } from 'svelte';
  import { page } from '$app/state';
  import { NAVIGATION } from '#lib/features/navigasi/roles.ts';
  import Merek from '#lib/ui/Merek.svelte';
  import NavAplikasi from '#lib/ui/NavAplikasi.svelte';
  import type { LayoutData } from './$types';

  let { data, children }: { data: LayoutData; children: Snippet } = $props();
</script>

<div class="min-h-dvh pb-24 laptop:pb-0 laptop:pl-60">
  <header
    class="flex items-center justify-between gap-4 px-4 pt-5 laptop:px-[clamp(16px,3vw,40px)] laptop:pt-7"
  >
    <Merek href="/app" />
  </header>
  <main
    class="mx-auto max-w-[1120px] px-4 py-5 laptop:px-[clamp(16px,3vw,40px)] laptop:py-[clamp(16px,3vw,28px)]"
  >
    {@render children()}
  </main>
</div>
<NavAplikasi label="Navigasi utama" items={NAVIGATION[data.role]} pathname={page.url.pathname} />
