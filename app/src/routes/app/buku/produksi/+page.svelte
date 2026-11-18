<script lang="ts">
  import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Resep dan produksi: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Resep dan produksi</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  HPP standar dihitung dari resep dengan biaya rata-rata bahan saat ini. Stok minus terjadi bila
  toko mencatat titipan sebelum produksi dicatat.
</p>
<ul class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
  {#each data.products as product (product.product_id)}
    <li class="flex flex-col gap-1 rounded-kartu border border-garis-tipis bg-lembar p-4">
      <a href="/app/buku/produksi/{product.product_id}" class="font-bold underline"
        >{product.name}</a
      >
      <span class="text-kecil">
        Stok barang jadi {formatThousands(product.qty)}, nilai {formatRupiah(product.value)}
      </span>
      <span class="text-kecil {product.qty < 0 ? 'font-semibold text-cap-merah' : ''}">
        {product.has_recipe
          ? `HPP standar ${formatRupiah(product.standard_cost)} per unit`
          : 'Belum ada resep'}
      </span>
    </li>
  {:else}
    <li class="rounded-kontrol bg-lembar p-4 text-kecil text-tinta-redup">Belum ada produk.</li>
  {/each}
</ul>
