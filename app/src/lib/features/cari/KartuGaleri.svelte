<script lang="ts">
  import Chip from '#lib/ui/Chip.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import { KIND_STYLES } from './jenis';
  import { photoSrc } from './search';
  import type { Listing } from './types';

  interface Props {
    listing: Listing;
    number: number;
    onOpen: (listing: Listing) => void;
  }

  let { listing, number, onOpen }: Props = $props();
  let cover = $derived(listing.photoIDs[0]);
  let style = $derived(KIND_STYLES[listing.kind]);
</script>

<article
  class="group relative flex w-full flex-col overflow-hidden rounded-kartu bg-lembar shadow-md shadow-tinta/10 transition hover:-translate-y-0.5 hover:shadow-lg hover:shadow-tinta/15 has-focus-visible:outline-3 has-focus-visible:outline-karbon motion-reduce:transition-none motion-reduce:hover:translate-y-0"
>
  <div class="relative aspect-[4/3] w-full overflow-hidden {style.cover}">
    {#if cover}
      <img
        src={photoSrc(cover)}
        alt=""
        loading="lazy"
        class="absolute inset-0 size-full object-cover transition duration-300 group-hover:scale-105 motion-reduce:transition-none"
      />
    {:else}
      <div class="absolute inset-x-6 top-8 bottom-0">
        <Ilustrasi id={style.illustration} isDecorative />
      </div>
    {/if}
    <span
      class="absolute top-3 left-3 inline-flex items-center gap-1.5 rounded-full bg-lembar py-1 pr-3 pl-1 text-[13px] leading-[18px] font-bold shadow-md shadow-tinta/15"
    >
      <span class="grid size-6 place-items-center rounded-full {style.tile}">
        <Ikon name={style.icon} size={14} />
      </span>
      <span class="angka"><span class="sr-only">{style.label} nomor </span>{number}</span>
    </span>
    {#if listing.distanceLabel}
      <span
        class="absolute right-3 bottom-3 inline-flex items-center gap-1 rounded-full bg-tinta px-2.5 py-1 text-[13px] leading-[18px] font-bold text-putih angka shadow-md shadow-tinta/20"
      >
        <Ikon name="lokasi" size={14} />{listing.distanceLabel}
      </span>
    {/if}
  </div>
  <div class="flex flex-1 flex-col gap-1.5 p-4">
    <h3 class="text-[17px] leading-6 font-bold">
      <button
        type="button"
        aria-haspopup="dialog"
        class="text-left after:absolute after:inset-0 after:content-[''] focus-visible:outline-none"
        onclick={() => onOpen(listing)}>{listing.title}</button
      >
    </h3>
    <p class="text-kecil text-tinta-redup">{listing.subtitle}</p>
    {#if listing.badges.length > 0}
      <p class="mt-1 flex flex-wrap gap-1.5">
        {#each listing.badges as badge (badge)}<Chip label={badge} />{/each}
      </p>
    {/if}
    <p class="mt-auto flex items-center justify-between gap-2 pt-2 text-kecil font-semibold">
      <span class="text-cap-hijau">{listing.status}</span>
      <span class="text-karbon" aria-hidden="true">Lihat detail</span>
    </p>
  </div>
</article>
