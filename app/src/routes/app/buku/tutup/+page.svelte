<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  let month = $state('');

  function close(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: '/ledger/periods',
      body: { month },
      success: `Periode ${month} ditutup.`,
    });
  }
</script>

<svelte:head>
  <title>Tutup buku bulan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Tutup buku bulan</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Syarat: bulan sudah berakhir, penyusutan bulan itu sudah diposting, dan tidak ada stok barang jadi
  minus. Peristiwa yang datang kemudian dibukukan di hari pertama periode terbuka. Hari ini
  {data.book.today}.
</p>
<form class="mt-6 flex max-w-sm flex-col gap-4" onsubmit={close}>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if action.message}<p role="status" class="font-semibold">{action.message}</p>{/if}
  <Isian label="Bulan" name="month" type="month" required bind:value={month} />
  <Tombol type="submit" isBusy={action.isBusy}>Tutup buku</Tombol>
</form>
