<script lang="ts">
  import Chip from '#lib/ui/Chip.svelte';
  import Dialog from '#lib/ui/Dialog.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { KIND_STYLES } from './jenis';
  import { photoSrc } from './search';
  import type { Listing } from './types';

  interface Props {
    listing: Listing | null;
    isOpen: boolean;
  }

  let { listing, isOpen = $bindable(false) }: Props = $props();
</script>

<Dialog title={listing?.title ?? 'Detail mitra'} bind:isOpen placement="bawah">
  {#if listing}
    <div class="mt-3 flex flex-col gap-4">
      {#if listing.photoIDs.length > 0}
        <ul class="-mx-1 flex snap-x gap-2 overflow-x-auto px-1 pb-1" aria-label="Foto">
          {#each listing.photoIDs as photo, index (photo)}
            <li class="w-[min(240px,70vw)] flex-none snap-start">
              <img
                src={photoSrc(photo)}
                alt="Foto {index + 1} {listing.title}"
                loading="lazy"
                class="aspect-[4/3] w-full rounded-kontrol bg-karbon-lembut object-cover"
              />
            </li>
          {/each}
        </ul>
      {:else}
        <div class="rounded-kartu px-6 pt-6 {KIND_STYLES[listing.kind].cover}">
          <div class="mx-auto max-w-[240px]">
            <Ilustrasi id={KIND_STYLES[listing.kind].illustration} isDecorative />
          </div>
        </div>
      {/if}
      <p class="flex flex-wrap items-center gap-x-3 gap-y-1 text-kecil text-tinta-redup">
        <span class="inline-flex items-center gap-2">
          <span
            class="grid size-7 place-items-center rounded-full {KIND_STYLES[listing.kind].tile}"
          >
            <Ikon name={KIND_STYLES[listing.kind].icon} size={16} />
          </span>
          {listing.subtitle}
        </span>
        {#if listing.distanceLabel}
          <span class="inline-flex items-center gap-1 font-semibold text-tinta angka">
            <Ikon name="lokasi" size={16} />Sekitar {listing.distanceLabel}
          </span>
        {/if}
      </p>
      {#if listing.badges.length > 0}
        <div class="flex flex-wrap gap-1.5">
          {#each listing.badges as badge (badge)}<Chip label={badge} />{/each}
        </div>
      {/if}
      {#if listing.description}<p class="text-isi">{listing.description}</p>{/if}
      <dl class="grid grid-cols-[minmax(0,1fr)] gap-x-4 gap-y-2 hp:grid-cols-[auto_minmax(0,1fr)]">
        {#each listing.facts as fact (fact.label)}
          <dt class="text-kecil font-semibold text-tinta-redup">{fact.label}</dt>
          <dd class="text-kecil">{fact.value}</dd>
        {/each}
      </dl>
      {#if listing.status}
        <p class="text-kecil font-semibold text-cap-hijau">{listing.status}</p>
      {/if}
      <div class="grid grid-cols-[minmax(0,1fr)] gap-2 hp:grid-cols-2">
        {#each listing.actions as action (action.label)}
          <Tombol
            href={action.href}
            variant={action.isPrimary ? 'utama' : 'garis'}
            class={action.isPrimary || listing.actions.length === 2 ? 'hp:col-span-2' : ''}
            >{action.label}</Tombol
          >
        {/each}
      </div>
    </div>
  {/if}
</Dialog>
