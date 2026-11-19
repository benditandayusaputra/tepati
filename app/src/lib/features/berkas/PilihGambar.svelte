<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { ImageDraft } from './draft.svelte';

  interface Props {
    draft: ImageDraft;
    storedID: string | null;
    isEditing: boolean;
    label: string;
    alt: string;
    icon: IconName;
    isRound?: boolean;
    canRemove?: boolean;
  }

  const PREVIEW_PX = 96;
  const ICON_PX = 36;
  let {
    draft,
    storedID,
    isEditing,
    label,
    alt,
    icon,
    isRound = false,
    canRemove = false,
  }: Props = $props();
  let source = $derived(draft.sourceFor(storedID));
  let shape = $derived(isRound ? 'rounded-full' : 'rounded-kartu');

  function choose(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (file) draft.choose(file);
    input.value = '';
  }
</script>

<div class="flex flex-wrap items-center gap-4">
  <div
    class="relative size-24 flex-none overflow-hidden bg-karbon-lembut shadow-md ring-4 shadow-tinta/10 ring-lembar {shape}"
  >
    {#if source}
      <img
        src={source}
        {alt}
        width={PREVIEW_PX}
        height={PREVIEW_PX}
        class="size-full object-cover"
      />
    {:else}
      <span class="grid size-full place-items-center text-karbon" aria-hidden="true">
        <Ikon name={icon} size={ICON_PX} />
      </span>
    {/if}
  </div>
  <div class="flex min-w-0 flex-col gap-2">
    <p class="font-semibold">
      {label}
      {#if draft.picked}
        <span class="ml-1 rounded-full bg-salinan-jastip px-2 py-0.5 text-[13px] text-cap-kuning">
          Belum disimpan
        </span>
      {/if}
    </p>
    {#if isEditing}
      <div class="flex flex-wrap gap-2">
        <label
          class="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-5 py-3 text-[15px] leading-5 font-bold hover:border-tinta has-focus-visible:outline-3 has-focus-visible:outline-karbon"
        >
          <Ikon name="kamera" size={18} />
          {source ? 'Ganti' : 'Pilih'}
          {label.toLowerCase()}
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            class="sr-only"
            onchange={choose}
          />
        </label>
        {#if canRemove && source}
          <Tombol
            variant="tolak"
            aria-label="Hapus {label.toLowerCase()}"
            onclick={() => draft.remove()}
          >
            Hapus
          </Tombol>
        {/if}
      </div>
    {/if}
    <p class="text-[13px] leading-[18px] text-tinta-redup">
      JPG, PNG, atau WebP. Gambar dikecilkan otomatis saat disimpan.
    </p>
  </div>
</div>
