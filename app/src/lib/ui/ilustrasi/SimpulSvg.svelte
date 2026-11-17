<svelte:options namespace="svg" />

<script lang="ts">
  import SimpulSvg from './SimpulSvg.svelte';
  import type { SvgNode } from './svg-tree';

  let { node }: { node: SvgNode } = $props();
</script>

{#if node.kind === 'text'}{node.text}{:else}<svelte:element this={node.tag} {...node.attributes}
    >{#each node.children as child, index (index)}<SimpulSvg node={child} />{/each}</svelte:element
  >{/if}
