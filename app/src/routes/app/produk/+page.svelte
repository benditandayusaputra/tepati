<script lang="ts">
  import { isFiltered } from '#lib/domain/daftar.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { PRODUCT_EMPTY, PRODUCT_VIEW, productFields } from '#lib/features/daftar/produk.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/produk';
</script>

<svelte:head>
  <title>Produk: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Produk</h1>
  <Tombol href="/app/produk/baru">Tambah produk</Tombol>
</div>

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar
    label="Produk"
    fields={productFields(data.categories)}
    values={data.filters}
    clearHref={PATH}
  />
  <IsiDaftar
    result={data.products}
    empty={PRODUCT_EMPTY}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={PRODUCT_VIEW}
  />
</div>
