<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { photoSrc } from '#lib/features/cari/search.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { PublicProductCard } from './types';

  interface Props {
    product: PublicProductCard;
    href: string;
  }

  let { product, href }: Props = $props();
</script>

<article
  class="group relative flex h-full flex-col overflow-hidden rounded-kartu bg-lembar shadow-md shadow-tinta/10 transition hover:-translate-y-0.5 hover:shadow-lg hover:shadow-tinta/15 motion-reduce:transition-none motion-reduce:hover:translate-y-0"
>
  <div class="relative aspect-[4/3] overflow-hidden bg-salinan-jual">
    {#if product.photo_file_id}
      <img
        src={photoSrc(product.photo_file_id)}
        alt=""
        loading="lazy"
        class="size-full object-cover transition duration-300 group-hover:scale-105 motion-reduce:transition-none"
      />
    {:else}
      <span class="grid size-full place-items-center text-cap-magenta">
        <Ikon name="keranjang" size={44} />
      </span>
    {/if}
  </div>
  <div class="flex flex-1 flex-col gap-1.5 p-4">
    <h3 class="font-bold">
      <a {href} class="text-tinta no-underline after:absolute after:inset-0 after:content-['']"
        >{product.name}</a
      >
    </h3>
    {#if product.category_name}<p><Chip label={product.category_name} /></p>{/if}
    {#if product.description}
      <p class="line-clamp-2 text-kecil text-tinta-redup">{product.description}</p>
    {/if}
    <p class="mt-auto pt-1 font-bold text-cap-magenta angka">
      {product.retail_price === null
        ? 'Harga belum diisi'
        : `${formatRupiah(product.retail_price)} per ${product.unit}`}
    </p>
  </div>
</article>
