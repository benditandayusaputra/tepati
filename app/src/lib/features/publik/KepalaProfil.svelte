<script lang="ts">
  import '#lib/ui/ilustrasi/animasi.css';
  import { KIND_STYLES } from '#lib/features/cari/jenis.ts';
  import { photoSrc } from '#lib/features/cari/search.ts';
  import type { ListingKind } from '#lib/features/cari/types.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import type { Snippet } from 'svelte';

  interface Props {
    kind: ListingKind;
    name: string;
    subtitle: string;
    logoFileID: string | null;
    coverFileID: string | undefined;
    stats: { icon: IconName; label: string }[];
    badges?: string[];
    actions?: Snippet;
  }

  let {
    kind,
    name,
    subtitle,
    logoFileID,
    coverFileID,
    stats,
    badges = [],
    actions,
  }: Props = $props();
  let style = $derived(KIND_STYLES[kind]);
</script>

<header class="overflow-hidden rounded-panel bg-lembar shadow-md shadow-tinta/10">
  <div class="relative h-44 overflow-hidden tablet:h-60 {style.cover}">
    {#if coverFileID}
      <img src={photoSrc(coverFileID)} alt="" class="absolute inset-0 size-full object-cover" />
    {:else}
      <div class="mx-auto h-full w-[280px] pt-4">
        <Ilustrasi id={style.illustration} isDecorative />
      </div>
    {/if}
  </div>
  <div class="flex flex-col gap-4 px-5 pb-5 tablet:flex-row tablet:items-end tablet:px-7">
    <div
      class="relative z-10 -mt-12 grid size-24 flex-none place-items-center overflow-hidden rounded-panel border-4 border-lembar shadow-md shadow-tinta/20 {style.tile}"
    >
      {#if logoFileID}
        <img src={photoSrc(logoFileID)} alt="Logo {name}" class="size-full object-cover" />
      {:else}
        <Ikon name={style.icon} size={40} />
      {/if}
    </div>
    <div class="flex min-w-0 flex-1 flex-col gap-1.5 tablet:pt-3">
      <p class="inline-flex items-center gap-1.5 text-kecil font-bold {style.ink}">
        <Ikon name={style.icon} size={16} />{style.label}
      </p>
      <h1 class="text-judul font-extrabold laptop:text-judul-bagian">{name}</h1>
      <p class="inline-flex items-center gap-1.5 text-tinta-redup">
        <Ikon name="lokasi" size={16} />{subtitle}
      </p>
      {#if badges.length > 0}
        <p class="mt-1 flex flex-wrap gap-1.5">
          {#each badges as badge (badge)}<Chip label={badge} />{/each}
        </p>
      {/if}
    </div>
    {#if actions}<div class="flex flex-wrap gap-2">{@render actions()}</div>{/if}
  </div>
  <ul class="flex flex-wrap gap-2 border-t border-garis-tipis px-5 py-4 tablet:px-7">
    {#each stats as stat (stat.label)}
      <li
        class="inline-flex items-center gap-2 rounded-full bg-kanvas px-3 py-1.5 text-kecil font-semibold"
      >
        <Ikon name={stat.icon} size={16} />{stat.label}
      </li>
    {/each}
  </ul>
</header>
