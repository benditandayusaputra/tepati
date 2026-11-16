<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Produk: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Produk</h1>
  <Tombol href="/app/produk/baru">Tambah produk</Tombol>
</div>

{#if data.products.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4 text-tinta-redup">
    Belum ada produk. Tambahkan produk pertama Anda.
  </p>
{:else}
  <ul class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each data.products as product (product.id)}
      <li>
        <a
          href="/app/produk/{product.id}"
          class="flex min-h-11 items-center gap-4 rounded-kartu bg-lembar p-4 no-underline shadow-lembar hover:outline-2"
        >
          <IkonTile name="kotak" />
          <span class="flex min-w-0 flex-col">
            <span class="font-bold">{product.name}</span>
            <span class="font-mono text-kecil">{product.sku}</span>
            <span class="text-kecil text-tinta-redup">
              {product.category_name}
              {#if product.suggested_retail_price !== null}, {formatRupiah(
                  product.suggested_retail_price,
                )}{/if}
              {#if product.is_perishable}, mudah basi{/if}
              {#if product.is_archived}, diarsipkan{:else if product.is_seeking_stores}, sedang
                mencari toko{/if}
            </span>
          </span>
        </a>
      </li>
    {/each}
  </ul>
{/if}
