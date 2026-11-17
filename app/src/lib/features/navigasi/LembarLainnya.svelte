<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import DaftarMenu from './DaftarMenu.svelte';
  import type { NavGroup } from './roles.ts';

  interface Props {
    groups: NavGroup[];
    currentHref: string | undefined;
    isOpen: boolean;
  }

  let { groups, currentHref, isOpen = $bindable() }: Props = $props();
  let dialog: HTMLDialogElement | undefined = $state();

  $effect(() => {
    if (!dialog) return;
    if (isOpen && !dialog.open) dialog.showModal();
    if (!isOpen && dialog.open) dialog.close();
  });
</script>

<dialog
  bind:this={dialog}
  aria-labelledby="judul-lainnya"
  class="mt-auto mb-0 max-h-[85dvh] w-full max-w-none rounded-t-panel bg-lembar p-0 text-tinta backdrop:bg-tinta/40 laptop:hidden"
  onclose={() => (isOpen = false)}
>
  <div
    class="sticky top-0 flex items-center justify-between border-b border-garis-tipis bg-lembar px-5 py-3"
  >
    <h2 id="judul-lainnya" class="text-judul-kartu font-bold">Semua menu</h2>
    <button
      type="button"
      class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-kontrol hover:bg-kanvas"
      aria-label="Tutup menu"
      onclick={() => (isOpen = false)}
    >
      <Ikon name="tutup" />
    </button>
  </div>
  <nav aria-label="Semua menu" class="px-3 pt-4 pb-[max(24px,env(safe-area-inset-bottom))]">
    <DaftarMenu {groups} {currentHref} onNavigate={() => (isOpen = false)} />
  </nav>
</dialog>
