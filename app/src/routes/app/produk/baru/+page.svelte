<script lang="ts">
  import FormProduk from '#lib/features/titip/FormProduk.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Tambah produk: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Tambah produk</h1>
<p class="mt-1 mb-6 max-w-[60ch] text-tinta-redup">
  Harga saran hanya nilai awal formulir ajuan. Harga yang berlaku selalu dari Kesepakatan dengan
  tiap toko.
</p>
<FormProduk categories={data.categories} />
