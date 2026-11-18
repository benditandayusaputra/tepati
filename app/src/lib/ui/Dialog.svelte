<script lang="ts">
  import type { Snippet } from 'svelte';
  import Ikon from './Ikon.svelte';
  import type { DialogPlacement } from './types';

  interface Props {
    title: string;
    isOpen?: boolean;
    placement?: DialogPlacement;
    children: Snippet;
    actions?: Snippet;
  }

  let {
    title,
    isOpen = $bindable(false),
    placement = 'tengah',
    children,
    actions,
  }: Props = $props();

  const id = $props.id();
  let dialog: HTMLDialogElement | undefined = $state();

  const PLACEMENT: Record<DialogPlacement, string> = {
    tengah: 'm-auto w-[min(480px,calc(100vw-32px))] rounded-kartu',
    bawah:
      'mx-0 mt-auto mb-0 w-full max-w-none rounded-t-panel laptop:m-auto laptop:w-[min(480px,calc(100vw-32px))] laptop:rounded-kartu',
  };

  $effect(() => {
    if (isOpen && !dialog?.open) dialog?.showModal();
    if (!isOpen && dialog?.open) dialog.close();
  });
</script>

<dialog
  bind:this={dialog}
  aria-labelledby="{id}-judul"
  onclose={() => (isOpen = false)}
  class="bg-lembar p-6 text-tinta shadow-lembar backdrop:bg-tinta/40 {PLACEMENT[placement]}"
>
  <div class="flex items-start justify-between gap-3">
    <h2 id="{id}-judul" class="text-judul-kartu font-bold">{title}</h2>
    <button
      type="button"
      aria-label="Tutup"
      class="-mt-2 -mr-2 inline-flex min-h-11 min-w-11 flex-none items-center justify-center rounded-kontrol"
      onclick={() => (isOpen = false)}
    >
      <Ikon name="tutup" />
    </button>
  </div>
  {@render children()}
  {#if actions}
    <div class="mt-5 flex flex-col-reverse gap-3 hp:flex-row hp:justify-end">
      {@render actions()}
    </div>
  {/if}
</dialog>
