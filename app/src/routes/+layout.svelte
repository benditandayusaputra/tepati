<script lang="ts">
  import '../app.css';
  import type { Snippet } from 'svelte';
  import PitaPwa from '#lib/features/pwa/PitaPwa.svelte';
  import { providePwa } from '#lib/features/pwa/pwa.svelte.ts';

  let { children }: { children: Snippet } = $props();
  const pwa = providePwa();

  $effect(() => {
    document.documentElement.dataset.hydrated = 'true';
    return pwa.connect();
  });
</script>

<PitaPwa />
{@render children()}
