<script lang="ts">
  import KartuEdit from '#lib/features/akun/KartuEdit.svelte';
  import { MAX_ORG_PHOTOS, PhotoDraft, storedImageURL } from '#lib/features/berkas/draft.svelte.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';

  interface Props {
    photoIDs: string[];
    message?: string;
  }

  let { photoIDs, message }: Props = $props();
  const photos = new PhotoDraft('ORG_PHOTO');
  let kept = $derived(photos.kept(photoIDs));
  let remaining = $derived(photos.remaining(photoIDs));
  let isEmpty = $derived(kept.length + photos.added.length === 0);
  const TILE =
    'relative aspect-[4/3] overflow-hidden rounded-kontrol bg-karbon-lembut shadow-md shadow-tinta/10';
  const REMOVE =
    'absolute top-1.5 right-1.5 grid size-11 place-items-center rounded-full bg-lembar text-cap-merah shadow-md shadow-tinta/20 hover:bg-salinan-jual';

  function choose(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    photos.add([...(input.files ?? [])], photoIDs);
    input.value = '';
  }
</script>

<KartuEdit
  title="Foto toko"
  caption="Sampai {MAX_ORG_PHOTOS} foto etalase atau suasana toko."
  icon="kamera"
  action="?/photos"
  success="Foto toko disimpan."
  {message}
  prepare={(formData) => photos.attach(formData, 'photo')}
  onReset={() => photos.reset()}
>
  {#snippet children(isEditing)}
    {#if isEmpty && !isEditing}
      <div class="flex items-center gap-4 rounded-kartu bg-kanvas p-4">
        <div class="w-28 flex-none"><Ilustrasi id="IL-01" isDecorative /></div>
        <p class="text-kecil text-tinta-redup">
          Belum ada foto toko. Tekan Edit untuk menambah foto etalase atau suasana toko.
        </p>
      </div>
    {:else}
      <ul class="grid grid-cols-2 gap-3 tablet:grid-cols-3">
        {#each kept as id, index (id)}
          <li class={TILE}>
            <img
              src={storedImageURL(id)}
              alt="Foto toko {index + 1}"
              class="size-full object-cover"
            />
            {#if isEditing}
              <button
                type="button"
                class={REMOVE}
                aria-label="Hapus foto toko {index + 1}"
                onclick={() => photos.remove(id)}
              >
                <Ikon name="tutup" size={18} />
              </button>
            {/if}
          </li>
        {/each}
        {#each photos.added as image, index (image.preview)}
          <li class="{TILE} ring-2 ring-karbon">
            <img src={image.preview} alt="Foto baru {index + 1}" class="size-full object-cover" />
            <span
              class="absolute bottom-1.5 left-1.5 rounded-full bg-karbon px-2 py-0.5 text-[13px] font-bold text-putih"
            >
              Baru
            </span>
            <button
              type="button"
              class={REMOVE}
              aria-label="Batalkan foto baru {index + 1}"
              onclick={() => photos.drop(image.preview)}
            >
              <Ikon name="tutup" size={18} />
            </button>
          </li>
        {/each}
        {#if isEditing && remaining > 0}
          <li>
            <label
              class="flex aspect-[4/3] cursor-pointer flex-col items-center justify-center gap-1 rounded-kontrol border-2 border-dashed border-garis-isian bg-kanvas p-2 text-center text-kecil font-semibold hover:border-tinta has-focus-visible:outline-3 has-focus-visible:outline-karbon"
            >
              <Ikon name="tambah" />
              Tambah foto
              <span class="text-[13px] font-normal text-tinta-redup">Sisa {remaining}</span>
              <input
                type="file"
                multiple
                accept="image/jpeg,image/png,image/webp"
                class="sr-only"
                onchange={choose}
              />
            </label>
          </li>
        {/if}
      </ul>
    {/if}
  {/snippet}
</KartuEdit>
