<script lang="ts">
  import FormAset from '#lib/features/buku/FormAset.svelte';
  import KartuAset from '#lib/features/buku/KartuAset.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Aset tetap: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Aset tetap</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Penyusutan bulan lalu diposting otomatis pukul 00.30 tanggal 1. Buka jadwal penyusutan untuk
  melihat rincian per bulan atau melepas aset.
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <section aria-labelledby="daftar-aset" class="flex flex-col gap-3">
    <h2 id="daftar-aset" class="text-judul-kartu font-bold">Daftar aset</h2>
    {#if data.assets.length === 0}
      <KeadaanKosong message="Belum ada aset tetap." />
    {:else}
      <div class="grid grid-cols-[repeat(auto-fit,minmax(18rem,1fr))] gap-3">
        {#each data.assets as asset (asset.id)}
          <KartuAset {asset} />
        {/each}
      </div>
    {/if}
  </section>
  <FormAset today={data.book.today} />
</div>
