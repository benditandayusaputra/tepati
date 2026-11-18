<script lang="ts">
  import { page } from '$app/state';
  import HalamanCari from '#lib/features/cari/HalamanCari.svelte';
  import { consignorListingOf } from '#lib/features/cari/listing.ts';
  import { categoryNamesOf } from '#lib/features/cari/options.ts';
  import SaringanPenitip from '#lib/features/cari/SaringanPenitip.svelte';
  import { nextPageHref, noticesOf } from '#lib/features/cari/search.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  let context = $derived({
    isSignedIn: data.isSignedIn,
    categoryNames: categoryNamesOf(data.categories),
  });
  let listings = $derived(
    data.result.consignors.map((consignor) => consignorListingOf(consignor, context)),
  );
</script>

<svelte:head>
  <title>Cari penitip dan produknya: Tepati</title>
  <meta
    name="description"
    content="Pembuat roti, kue, dan makanan rumahan yang mencari toko untuk dititipi."
  />
</svelte:head>

<HalamanCari
  kind="penitip"
  title="Cari penitip dan produknya"
  lead="Pembuat roti, kue, keripik, dan makanan rumahan yang mencari toko. Lokasi penitip dibulatkan, jadi jaraknya perkiraan."
  {listings}
  notices={noticesOf(data.result, data.isSignedIn)}
  emptyMessage="Belum ada penitip yang cocok dengan saringan."
  nextHref={nextPageHref(page.url, data.result.next_cursor)}
  canUseBusiness={data.isSignedIn}
>
  {#snippet filters()}
    <SaringanPenitip filters={data.filters} categories={data.categories} />
  {/snippet}
</HalamanCari>
