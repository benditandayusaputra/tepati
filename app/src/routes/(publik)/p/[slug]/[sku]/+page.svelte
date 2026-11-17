<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let product = $derived(data.view.product);
  let legality = $derived(
    [
      data.view.nib && `NIB ${data.view.nib}`,
      data.view.distribution_permit && `Izin edar ${data.view.distribution_permit}`,
      data.view.halal_certificate && `Sertifikat halal ${data.view.halal_certificate}`,
    ].filter(Boolean),
  );
</script>

<svelte:head>
  <title>{product.name}: Tepati</title>
</svelte:head>

<article class="flex flex-col gap-4">
  {#if product.photo_file_id}
    <img
      src="/api/files/{product.photo_file_id}"
      alt={product.name}
      class="max-h-80 rounded-kartu object-cover"
    />
  {/if}
  <h1 class="text-judul font-extrabold">{product.name}</h1>
  <p class="text-tinta-redup">
    Dibuat oleh {data.view.consignor_name}, {data.view.city_name}.
    {#if product.suggested_retail_price !== null}Harga saran {formatRupiah(
        product.suggested_retail_price,
      )}.{/if}
  </p>
  {#if product.description}<p>{product.description}</p>{/if}
  {#if product.composition}
    <section>
      <h2 class="font-bold">Komposisi</h2>
      <p class="text-kecil">{product.composition}</p>
    </section>
  {/if}
  <section>
    <h2 class="font-bold">Legalitas yang dinyatakan pembuat</h2>
    <p class="text-kecil">{legality.length > 0 ? legality.join(', ') : 'Belum diisi pembuat.'}</p>
  </section>
  <section>
    <h2 class="font-bold">Dijual di</h2>
    {#if data.view.stores.length === 0}
      <p class="text-kecil text-tinta-redup">Belum ada toko yang menampilkan produk ini.</p>
    {:else}
      <ul class="mt-2 flex flex-col gap-2">
        {#each data.view.stores as store (store.slug)}
          <li>
            <a href="/t/{store.slug}" class="font-semibold">{store.name}</a>, {store.address}, {store.city_name}
          </li>
        {/each}
      </ul>
    {/if}
  </section>
</article>
