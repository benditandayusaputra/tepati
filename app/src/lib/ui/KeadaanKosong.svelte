<script lang="ts">
  import type { Snippet } from 'svelte';
  import IkonTile from './IkonTile.svelte';
  import type { IconName } from './ikon';
  import Ilustrasi from './Ilustrasi.svelte';
  import type { IllustrationID } from './ilustrasi/index';

  interface Props {
    message: string;
    icon?: IconName;
    illustration?: IllustrationID;
    children?: Snippet;
  }

  let { message, icon = 'kotak', illustration, children }: Props = $props();
</script>

<div
  class="flex flex-col gap-3 rounded-kontrol bg-lembar p-4 hp:flex-row hp:flex-wrap hp:items-center"
>
  {#if illustration}
    <div class="w-full max-w-40 flex-none"><Ilustrasi id={illustration} isDecorative /></div>
  {:else}
    <IkonTile name={icon} />
  {/if}
  <p class="text-tinta-redup hp:flex-[1_1_160px]">{message}</p>
  {@render children?.()}
</div>
