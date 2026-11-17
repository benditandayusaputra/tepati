<script lang="ts">
  import '../app.css';
  import type { Snippet } from 'svelte';

  let { children }: { children: Snippet } = $props();

  $effect(() => {
    document.documentElement.dataset.hydrated = 'true';
  });
</script>

{@render children()}
