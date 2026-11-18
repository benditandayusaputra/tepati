<script lang="ts">
  import Dialog from './Dialog.svelte';
  import { useConfirmation } from './konfirmasi.svelte.ts';
  import Tombol from './Tombol.svelte';

  const confirmation = useConfirmation();
  let prompt = $derived(confirmation.current);

  function closed(isOpen: boolean) {
    if (!isOpen) confirmation.answer(false);
  }
</script>

<Dialog title={prompt?.title ?? ''} bind:isOpen={() => prompt !== null, closed}>
  {#if prompt}
    <p class="mt-2">{prompt.message}</p>
  {/if}
  {#snippet actions()}
    {#if prompt}
      <Tombol variant="garis" onclick={() => confirmation.answer(false)}>
        {prompt.cancelLabel}
      </Tombol>
      <Tombol
        variant={prompt.tone === 'bahaya' ? 'tolak' : 'utama'}
        onclick={() => confirmation.answer(true)}
      >
        {prompt.confirmLabel}
      </Tombol>
    {/if}
  {/snippet}
</Dialog>
