<script lang="ts">
  import { iconShapes, type IconName } from './ikon';

  interface Props {
    name: IconName;
    size?: number;
    strokeWidth?: number;
  }

  let { name, size = 24, strokeWidth = 1.8 }: Props = $props();
  let shapes = $derived(iconShapes(name));
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={strokeWidth}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
  class="flex-none"
>
  {#each shapes as shape, index (index)}
    <svelte:element this={shape.tag} {...shape.attributes} />
  {/each}
</svg>
