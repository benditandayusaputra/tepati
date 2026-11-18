<script lang="ts">
  import { page } from '$app/state';

  const KEPT = ['asal', 'lat', 'lng', 'kota', 'tampilan'];

  let kept = $derived(
    KEPT.flatMap((name) => {
      const value = page.url.searchParams.get(name);
      return value ? [{ name, value }] : [];
    }),
  );
</script>

{#each kept as parameter (parameter.name)}
  <input type="hidden" name={parameter.name} value={parameter.value} />
{/each}
