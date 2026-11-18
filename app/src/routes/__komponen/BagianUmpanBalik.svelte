<script lang="ts">
  import Dialog from '#lib/ui/Dialog.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';

  const toasts = useToasts();
  let isDialogOpen = $state(false);

  function showToast() {
    toasts.show({
      tone: 'berhasil',
      message: 'Hitungan disimpan.',
      action: { label: 'Lihat', href: '/__komponen' },
    });
  }
</script>

<section aria-labelledby="umpan-balik" class="flex flex-col gap-3">
  <h2 id="umpan-balik" class="text-judul-kartu font-bold">Toast dan dialog</h2>
  <div class="flex flex-wrap gap-3">
    <Tombol variant="garis" onclick={showToast}>Tampilkan toast</Tombol>
    <Tombol variant="garis" onclick={() => (isDialogOpen = true)}>Buka dialog</Tombol>
  </div>
  <Dialog title="Tolak hitungan?" bind:isOpen={isDialogOpen}>
    <p class="mt-2 text-tinta-redup">Toko punya waktu 72 jam untuk menanggapi.</p>
    {#snippet actions()}
      <Tombol variant="garis" onclick={() => (isDialogOpen = false)}>Batal</Tombol>
      <Tombol variant="tolak" onclick={() => (isDialogOpen = false)}>Tolak hitungan</Tombol>
    {/snippet}
  </Dialog>
</section>
