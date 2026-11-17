<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let profile = $derived(data.profile);
  let legality = $derived(
    [
      profile.has_nib && 'NIB',
      profile.has_distribution_permit && 'izin edar',
      profile.has_halal_certificate && 'sertifikat halal',
    ].filter(Boolean),
  );
</script>

<svelte:head>
  <title>{profile.name}: Tepati</title>
  <meta name="description" content="{profile.name}, {profile.city_name}. {profile.description}" />
</svelte:head>

<div class="flex flex-col gap-5">
  <section class="flex flex-col gap-2 rounded-kartu bg-lembar p-6">
    <h1 class="text-judul font-extrabold">{profile.name}</h1>
    <p class="text-tinta-redup">Penitip di {profile.district}, {profile.city_name}</p>
    {#if profile.description}<p>{profile.description}</p>{/if}
    <p class="text-kecil">
      Menitip di {profile.partner_count} toko mitra.
      {legality.length > 0
        ? `Menyatakan punya ${legality.join(', ')}.`
        : 'Belum menyatakan legalitas usaha.'}
    </p>
  </section>
  <section aria-labelledby="produk-penitip">
    <h2 id="produk-penitip" class="text-judul-kartu font-bold">Produk</h2>
    <ul class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 laptop:grid-cols-3">
      {#each profile.products as product (product.sku)}
        <li class="flex flex-col gap-1 rounded-kartu bg-lembar p-4">
          <a href="/p/{profile.slug}/{product.sku}" class="font-bold">{product.name}</a>
          {#if product.retail_price !== null}
            <span class="text-kecil angka">
              Harga saran {formatRupiah(product.retail_price)} per {product.unit}
            </span>
          {/if}
          {#if product.description}
            <span class="text-kecil text-tinta-redup">{product.description}</span>
          {/if}
        </li>
      {:else}
        <li class="rounded-kartu bg-lembar p-4 text-tinta-redup">Belum ada produk.</li>
      {/each}
    </ul>
  </section>
</div>
