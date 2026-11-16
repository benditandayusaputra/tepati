<script lang="ts">
  import type { Snippet } from 'svelte';
  import Merek from '#lib/ui/Merek.svelte';

  let { children }: { children: Snippet } = $props();
</script>

<div class="wadah flex min-h-dvh flex-col gap-6 py-6">
  <header><Merek /></header>
  <main class="w-full max-w-[480px] self-center rounded-kartu bg-lembar p-6 hp:p-8">
    {@render children()}
  </main>
</div>
