<script lang="ts">
  import Ikon from './Ikon.svelte';
  import type { IconName } from './ikon';

  interface Props {
    fileID: string | null;
    icon: IconName;
  }

  let { fileID, icon }: Props = $props();

  const SIZE = 40;
  const ICON_SIZE = 20;
  let hasFailed = $state(false);
</script>

{#if fileID && !hasFailed}
  <img
    src="/api/files/{fileID}"
    alt=""
    loading="lazy"
    width={SIZE}
    height={SIZE}
    class="size-10 flex-none rounded-ikon bg-karbon-lembut object-cover shadow-lembar"
    onerror={() => (hasFailed = true)}
  />
{:else}
  <span
    aria-hidden="true"
    class="flex size-10 flex-none items-center justify-center rounded-ikon bg-karbon-lembut text-karbon"
  >
    <Ikon name={icon} size={ICON_SIZE} />
  </span>
{/if}
