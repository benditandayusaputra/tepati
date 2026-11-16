<script lang="ts">
  import { pageHref } from '#lib/domain/dates.ts';
  import KartuToko from '#lib/features/titip/KartuToko.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const RADIUS_OPTIONS = [
    { value: '0', label: 'Semua jarak' },
    { value: '2', label: 'Sampai 2 km' },
    { value: '5', label: 'Sampai 5 km' },
    { value: '10', label: 'Sampai 10 km' },
    { value: '25', label: 'Sampai 25 km' },
  ];

  let categoryNames = $derived(
    Object.fromEntries(data.categories.map((category) => [category.code, category.name])),
  );
  let categoryOptions = $derived(
    data.categories.map((category) => ({ value: category.code, label: category.name })),
  );
  let nextHref = $derived(pageHref(data.filters, data.result.next_cursor));
</script>

<svelte:head>
  <title>Cari toko: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Cari toko untuk dititipi</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Toko diurutkan dari yang terdekat dengan lokasi usaha Anda.
</p>

<form
  method="GET"
  class="mt-5 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)_auto] tablet:items-end"
>
  <Isian label="Cari nama toko" name="q" type="search" value={data.filters.q} />
  <Pilihan
    label="Jarak"
    name="radius"
    options={RADIUS_OPTIONS}
    value={data.filters.radius || '0'}
  />
  <Pilihan
    label="Kategori diterima"
    name="kategori"
    options={categoryOptions}
    placeholder="Semua kategori"
    value={data.filters.kategori}
  />
  <Tombol type="submit">Terapkan</Tombol>
</form>

{#if data.result.needs_origin}
  <p class="mt-4 rounded-kontrol bg-karbon-lembut p-3 text-kecil">
    Tentukan lokasi usaha Anda di halaman usaha agar toko bisa diurutkan dari yang terdekat.
  </p>
{/if}
{#if data.result.is_radius_wider}
  <p role="status" class="mt-4 rounded-kontrol bg-salinan-jastip p-3 text-kecil">
    Hasil di jarak itu kurang dari lima, jadi pencarian diperluas sampai
    {data.result.radius_km === 0 ? 'semua jarak' : `${data.result.radius_km} km`}.
  </p>
{/if}

{#if data.result.stores.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada toko yang cocok.</p>
{:else}
  <ul class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each data.result.stores as store (store.id)}
      <li><KartuToko {store} {categoryNames} /></li>
    {/each}
  </ul>
{/if}
{#if data.result.next_cursor}
  <Tombol class="mt-4" variant="garis" href={nextHref}>Muat berikutnya</Tombol>
{/if}
