<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import FormProduksi from '#lib/features/buku/FormProduksi.svelte';
  import FormResep from '#lib/features/buku/FormResep.svelte';
  import type { PageProps } from './$types';

  const CENTS = 100;

  let { data }: PageProps = $props();
  let unitCost = $derived(
    `${formatRupiah(Math.floor(data.cost.standard_cents / CENTS))},${String(data.cost.standard_cents % CENTS).padStart(2, '0')}`,
  );
</script>

<svelte:head>
  <title>Resep {data.product?.name ?? ''}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Resep dan produksi {data.product?.name ?? ''}</h1>

<section aria-labelledby="hpp" class="mt-6 rounded-kartu border border-garis-tipis bg-lembar p-5">
  <h2 id="hpp" class="text-judul-kartu font-bold">HPP dan harga saran</h2>
  {#if data.cost.standard_cost > 0}
    <p class="mt-2">HPP standar {unitCost} per unit</p>
    <p class="text-kecil">
      Harga setor minimal {formatRupiah(data.cost.suggested_deposit)}, harga jual minimal dengan
      komisi 20% {formatRupiah(data.cost.suggested_retail)}, untuk target margin
      {data.cost.target_bps / CENTS}%.
    </p>
  {:else}
    <p class="mt-2 text-kecil text-tinta-redup">Simpan resep untuk melihat HPP standar.</p>
  {/if}
</section>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <FormResep
    productID={data.product?.product_id ?? ''}
    cost={data.cost}
    materials={data.materials}
  />
  {#if data.cost.standard_cost > 0}
    <FormProduksi productID={data.product?.product_id ?? ''} today={data.book.today} />
  {/if}
</div>
