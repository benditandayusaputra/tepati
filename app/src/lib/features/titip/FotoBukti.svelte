<script lang="ts">
  import AmbilFoto from '#lib/features/berkas/AmbilFoto.svelte';

  interface Props {
    label: string;
    photos: string[];
    pending?: Blob[];
    stamp: () => string;
    max?: number;
    error?: string;
  }

  let {
    label,
    photos = $bindable(),
    pending = $bindable([]),
    stamp,
    max = 3,
    error,
  }: Props = $props();
  let count = $derived(photos.length + pending.length);
</script>

<div class="flex flex-col gap-2">
  {#if photos.length > 0}
    <ul class="flex flex-wrap gap-2">
      {#each photos as photo, index (photo)}
        <li class="relative">
          <img
            src="/api/files/{photo}"
            alt="Foto bukti {index + 1}"
            class="size-24 rounded-kontrol object-cover"
          />
          <button
            type="button"
            class="absolute top-1 right-1 min-h-11 min-w-11 rounded-kontrol bg-lembar text-kecil font-bold"
            aria-label="Hapus foto bukti {index + 1}"
            onclick={() => (photos = photos.filter((item) => item !== photo))}>x</button
          >
        </li>
      {/each}
    </ul>
  {/if}
  {#if pending.length > 0}
    <ul class="flex flex-col gap-2">
      {#each pending as photo, index (photo)}
        <li
          class="flex items-center justify-between gap-3 rounded-kontrol bg-salinan-jastip p-3 text-kecil"
        >
          <span
            >Foto {photos.length + index + 1} tersimpan di HP, diunggah saat sinyal kembali.</span
          >
          <button
            type="button"
            class="min-h-11 min-w-11 rounded-kontrol bg-lembar font-bold"
            aria-label="Hapus foto tersimpan {index + 1}"
            onclick={() => (pending = pending.filter((item) => item !== photo))}>x</button
          >
        </li>
      {/each}
    </ul>
  {/if}
  {#if count < max}
    <AmbilFoto
      {label}
      purpose="EVIDENCE"
      source="CAMERA"
      {stamp}
      onUploaded={(id) => (photos = [...photos, id])}
      onOffline={(image) => (pending = [...pending, image])}
    />
  {/if}
  {#if error}
    <p role="alert" class="text-[13px] font-semibold text-cap-merah">{error}</p>
  {/if}
</div>
