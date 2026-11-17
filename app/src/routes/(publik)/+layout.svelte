<script lang="ts">
  import type { Snippet } from 'svelte';
  import Merek from '#lib/ui/Merek.svelte';

  let { children }: { children: Snippet } = $props();
</script>

<div
  class="mx-auto flex min-h-dvh max-w-[960px] flex-col gap-6 px-4 py-6 laptop:px-[clamp(16px,3vw,40px)]"
>
  <header>
    <Merek href="/" />
  </header>
  <main>
    {@render children()}
  </main>
</div>
