<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import KartuJurnal from '#lib/features/buku/KartuJurnal.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import TabelHalaman from '#lib/ui/TabelHalaman.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let entries = $derived(data.entries);
  let pageCount = $derived(Math.max(1, Math.ceil(entries.total / entries.size)));
  let download = $derived(
    `/app/buku/jurnal/unduh?${new URLSearchParams({
      dari: data.period.from,
      sampai: data.period.to,
      q: data.query,
    }).toString()}`,
  );

  function changePage(next: number) {
    const query = { ...Object.fromEntries(page.url.searchParams), halaman: String(next) };
    void goto(`?${new URLSearchParams(query).toString()}`);
  }
</script>

<svelte:head>
  <title>Jurnal Umum: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Jurnal Umum</h1>
  <div class="flex flex-wrap gap-3">
    <Tombol href="/app/buku/jurnal/baru">Jurnal manual</Tombol>
    <Tombol variant="garis" href={download} download="">
      <Ikon name="unduh" size={18} />
      Unduh Excel
    </Tombol>
  </div>
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Jurnal otomatis terisi dari catatan Tepati. Jurnal yang sudah diposting tidak bisa diubah, hanya
  dibalik.
</p>
<form method="GET" class="mt-4 flex flex-wrap items-end gap-3">
  <Isian label="Dari" name="dari" type="date" value={data.period.from} />
  <Isian label="Sampai" name="sampai" type="date" value={data.period.to} />
  <Isian label="Cari nomor, keterangan, atau dokumen" name="q" type="search" value={data.query} />
  <Tombol type="submit" variant="garis">Cari</Tombol>
</form>
<p role="status" class="mt-3 text-kecil text-tinta-redup">{entries.total} jurnal</p>

{#if entries.entries.length === 0}
  <div class="mt-4">
    {#if data.query}
      <KeadaanKosong message="Tidak ada jurnal yang cocok dengan pencarian." />
    {:else}
      <KeadaanKosong message="Belum ada jurnal pada periode ini.">
        <Tombol variant="garis" href="/app/buku/catat">Catat transaksi</Tombol>
      </KeadaanKosong>
    {/if}
  </div>
{:else}
  <div class="mt-4 grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each entries.entries as entry (entry.id)}
      <KartuJurnal {entry} />
    {/each}
  </div>
  {#if pageCount > 1}
    <div class="mt-4">
      <TabelHalaman label="jurnal" page={entries.page} {pageCount} onChange={changePage} />
    </div>
  {/if}
{/if}
