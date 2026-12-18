<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import '#lib/ui/ilustrasi/animasi.css';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Snippet } from 'svelte';
  import DetailMitra from './DetailMitra.svelte';
  import { KIND_STYLES } from './jenis';
  import KartuGaleri from './KartuGaleri.svelte';
  import PetaMitra from './PetaMitra.svelte';
  import PilihAsal from './PilihAsal.svelte';
  import { hasActiveFilter, MAP_VIEW, originOf, pointHref, viewOf } from './search';
  import TampilanCari from './TampilanCari.svelte';
  import type { GeoPoint, Listing, ListingKind } from './types';

  interface Props {
    kind: ListingKind;
    title: string;
    lead: string;
    listings: Listing[];
    notices: string[];
    emptyMessage: string;
    nextHref: string | null;
    canUseBusiness: boolean;
    filters: Snippet;
  }

  let {
    kind,
    title,
    lead,
    listings,
    notices,
    emptyMessage,
    nextHref,
    canUseBusiness,
    filters,
  }: Props = $props();

  let selected: Listing | null = $state(null);
  let isDetailOpen = $state(false);
  let view = $derived(viewOf(page.url));
  let style = $derived(KIND_STYLES[kind]);
  let origin = $derived(originOf(page.url));
  let isFiltered = $derived(hasActiveFilter(page.url));

  function open(listing: Listing) {
    selected = listing;
    isDetailOpen = true;
  }

  function pick(point: GeoPoint) {
    void goto(pointHref(page.url, point), { reset: false });
  }
</script>

<div class="flex flex-col gap-5">
  <header
    class="grid items-center gap-5 overflow-hidden rounded-panel p-5 shadow-md shadow-tinta/10 laptop:grid-cols-[minmax(0,1fr)_minmax(0,300px)] laptop:p-8 {style.cover}"
  >
    <div class="flex flex-col gap-3">
      <span
        class="grid size-12 place-items-center rounded-ikon bg-lembar shadow-md shadow-tinta/15 {style.ink}"
      >
        <Ikon name={style.icon} size={26} />
      </span>
      <h1 class="text-judul font-extrabold laptop:text-judul-bagian">{title}</h1>
      <p class="max-w-[60ch] text-tinta-redup">{lead}</p>
      <p
        class="inline-flex w-fit items-center gap-2 rounded-full bg-lembar px-3 py-1.5 text-kecil font-bold shadow-sm shadow-tinta/10"
      >
        <Ikon name="cari" size={16} /><span class="angka">{listings.length}</span> hasil ditampilkan
      </p>
    </div>
    <div class="mx-auto hidden w-full max-w-[300px] hp:block">
      <Ilustrasi id={style.illustration} isDecorative />
    </div>
  </header>
  {@render filters()}
  <div class="flex flex-col gap-4 laptop:flex-row laptop:items-end laptop:justify-between">
    <PilihAsal {canUseBusiness} />
    <TampilanCari />
  </div>
  {#each notices as notice (notice)}
    <p role="status" class="rounded-kontrol bg-salinan-jastip p-3 text-kecil">{notice}</p>
  {/each}
  {#if view === MAP_VIEW}
    <PetaMitra {listings} {origin} onOpen={open} onPick={pick} />
  {/if}
  {#if listings.length === 0}
    <KeadaanKosong
      illustration={style.illustration}
      message={isFiltered ? emptyMessage : style.none}
    >
      {#if isFiltered}
        <Tombol variant="garis" href={page.url.pathname}>Hapus filter</Tombol>
      {/if}
    </KeadaanKosong>
  {:else}
    <h2 class="sr-only">Hasil pencarian</h2>
    <ul
      class="grid grid-cols-[minmax(0,1fr)] gap-4 hp:grid-cols-2 laptop:grid-cols-3 desktop:grid-cols-4"
    >
      {#each listings as listing, index (listing.id)}
        <li class="flex"><KartuGaleri {listing} number={index + 1} onOpen={open} /></li>
      {/each}
    </ul>
  {/if}
  {#if nextHref}
    <Tombol class="self-center" variant="garis" href={nextHref}>Muat berikutnya</Tombol>
  {/if}
</div>

<DetailMitra listing={selected} bind:isOpen={isDetailOpen} />
