<script lang="ts">
  import { page } from '$app/state';
  import HalamanCari from '#lib/features/cari/HalamanCari.svelte';
  import { storeListingOf } from '#lib/features/cari/listing.ts';
  import { categoryNamesOf } from '#lib/features/cari/options.ts';
  import SaringanToko from '#lib/features/cari/SaringanToko.svelte';
  import { nextPageHref, noticesOf } from '#lib/features/cari/search.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  let context = $derived({
    isSignedIn: data.isSignedIn,
    categoryNames: categoryNamesOf(data.categories),
  });
  let listings = $derived(data.result.stores.map((store) => storeListingOf(store, context)));
</script>

<svelte:head>
  <title>Cari toko untuk dititipi: Tepati</title>
  <meta
    name="description"
    content="Toko, warung, dan kantin yang menerima titipan di sekitar Anda."
  />
</svelte:head>

<HalamanCari
  kind="toko"
  title="Cari toko untuk dititipi"
  lead="Warung, kantin, dan toko yang menerima titip jual, diurutkan dari yang terdekat dengan titik asal Anda."
  {listings}
  notices={noticesOf(data.result, data.isSignedIn)}
  emptyMessage="Belum ada toko yang cocok dengan saringan."
  nextHref={nextPageHref(page.url, data.result.next_cursor)}
  canUseBusiness={data.isSignedIn}
>
  {#snippet filters()}
    <SaringanToko filters={data.filters} categories={data.categories} />
  {/snippet}
</HalamanCari>
