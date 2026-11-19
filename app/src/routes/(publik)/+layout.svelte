<script lang="ts">
  import KepalaPublik from '#lib/features/publik/KepalaPublik.svelte';
  import type { LayoutProps } from './$types';

  let { data, children }: LayoutProps = $props();
</script>

<KepalaPublik isSignedIn={data.isSignedIn} />
<main class="wadah py-6 laptop:py-8">
  {@render children()}
</main>
