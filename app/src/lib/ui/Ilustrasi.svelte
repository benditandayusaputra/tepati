<script lang="ts">
  import { illustration, type IllustrationID } from './ilustrasi/index';
  import SimpulSvg from './ilustrasi/SimpulSvg.svelte';
  import { renameId, type SvgElement } from './ilustrasi/svg-tree';

  const CLIP_ID = 'klipKirim';

  interface Props {
    id: IllustrationID;
    isDecorative?: boolean;
  }

  let { id, isDecorative = false }: Props = $props();
  const uid = $props.id();
  let tree = $derived(renameId(illustration(id), CLIP_ID, `${CLIP_ID}-${uid}`) as SvgElement);
  let { role, 'aria-label': label, ...attributes } = $derived(tree.attributes);
</script>

<svg
  {...attributes}
  role={isDecorative ? undefined : role}
  aria-label={isDecorative ? undefined : label}
  aria-hidden={isDecorative ? 'true' : undefined}
  class="block h-auto w-full"
>
  {#each tree.children as child, index (index)}<SimpulSvg node={child} />{/each}
</svg>
