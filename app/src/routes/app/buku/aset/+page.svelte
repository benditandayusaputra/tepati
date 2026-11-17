<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import FormAset from '#lib/features/buku/FormAset.svelte';
  import { ASSET_ACCOUNTS } from '#lib/features/buku/labels.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const disposal = new ActionState();

  function dispose(assetID: string) {
    void disposal.run({
      method: 'POST',
      path: `/ledger/assets/${assetID}/dispose`,
      body: { proceeds: 0, paid_to: 'CASH', disposed_on: data.book.today },
      success: 'Aset dihapus dari daftar.',
    });
  }
</script>

<svelte:head>
  <title>Aset tetap: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Aset tetap</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Penyusutan bulan lalu diposting otomatis pukul 00.30 tanggal 1. Hari ini {data.book.today}.
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <section aria-labelledby="daftar-aset" class="flex flex-col gap-3">
    <h2 id="daftar-aset" class="text-judul-kartu font-bold">Daftar aset</h2>
    {#if disposal.error}<p role="alert" class="font-semibold text-cap-merah">
        {disposal.error}
      </p>{/if}
    {#each data.assets as asset (asset.id)}
      <article class="flex flex-col gap-1 rounded-kartu bg-lembar p-4 shadow-lembar">
        <h3 class="font-bold">{asset.name}</h3>
        <p class="text-kecil">
          {ASSET_ACCOUNTS[asset.account] ?? asset.account}, diperoleh {asset.acquired_on}, harga
          {formatRupiah(asset.cost)}, {asset.useful_months} bulan
        </p>
        <p class="text-kecil">
          Akumulasi penyusutan {formatRupiah(asset.accumulated)}, penyusutan bulan ini
          {formatRupiah(asset.monthly)}
        </p>
        <p class="font-semibold">Nilai buku {formatRupiah(asset.book_value)}</p>
        {#if asset.is_disposed}
          <p class="text-kecil text-tinta-redup">Sudah dilepas</p>
        {:else}
          <Tombol variant="garis" onclick={() => dispose(asset.id)}
            >Hapus {asset.name} tanpa hasil</Tombol
          >
        {/if}
      </article>
    {:else}
      <p class="rounded-kontrol bg-lembar p-4 text-kecil text-tinta-redup">Belum ada aset tetap.</p>
    {/each}
  </section>
  <FormAset today={data.book.today} />
</div>
