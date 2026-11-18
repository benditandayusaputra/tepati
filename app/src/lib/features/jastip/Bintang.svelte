<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import { RATING_SCALE } from './labels';

  interface Props {
    rating: number;
    size?: number;
  }

  const DEFAULT_SIZE = 18;

  let { rating, size = DEFAULT_SIZE }: Props = $props();
  const stars = Array.from({ length: RATING_SCALE }, (_, index) => index + 1);
</script>

<span role="img" aria-label="{rating} dari {RATING_SCALE} bintang" class="inline-flex gap-0.5">
  {#each stars as star (star)}
    <span class={star <= rating ? 'text-cap-kuning [&_svg]:fill-current' : 'text-tinta-redup'}>
      <Ikon name="bintang" {size} />
    </span>
  {/each}
</span>
