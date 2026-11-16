<script lang="ts">
  import ProfilDasar from '#lib/features/usaha/ProfilDasar.svelte';
  import { ORGANIZATION_TYPE_LABELS } from '#lib/features/usaha/types.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();

  const TYPE_HINTS = {
    STORE: 'Warung, kantin, kios, atau toko yang menerima titipan.',
    CONSIGNOR: 'UMKM yang menitipkan produk ke toko.',
    JASTIPER: 'Pembuka jasa titip belanja dari kota lain.',
  } as const;
  const TYPES = Object.keys(TYPE_HINTS) as (keyof typeof TYPE_HINTS)[];
  const initialType = () => form?.values?.type ?? '';
  let selectedType = $state(initialType());
</script>

<svelte:head>
  <title>Daftarkan usaha: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Daftarkan usaha</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Satu akun memiliki satu usaha. Tipe usaha tidak bisa diubah setelah disimpan.
</p>

<form method="POST" class="mt-6 flex max-w-[640px] flex-col gap-4">
  <fieldset class="flex flex-col gap-2">
    <legend class="text-kecil font-semibold">Tipe usaha</legend>
    {#each TYPES as type (type)}
      <label
        class="flex min-h-11 items-start gap-3 rounded-kontrol border-[1.5px] bg-lembar p-3 {selectedType ===
        type
          ? 'border-karbon'
          : 'border-garis-isian'}"
      >
        <input
          type="radio"
          name="type"
          value={type}
          required
          bind:group={selectedType}
          class="mt-1 size-5 flex-none accent-karbon"
        />
        <span>
          <span class="block font-bold">{ORGANIZATION_TYPE_LABELS[type]}</span>
          <span class="block text-kecil text-tinta-redup">{TYPE_HINTS[type]}</span>
        </span>
      </label>
    {/each}
    {#if form?.errors?.type}
      <p class="text-[13px] font-semibold text-cap-merah">{form.errors.type}</p>
    {/if}
  </fieldset>

  <ProfilDasar provinces={data.provinces} values={form?.values ?? {}} errors={form?.errors ?? {}} />

  {#if form?.message}
    <p role="alert" class="font-semibold text-cap-merah">{form.message}</p>
  {/if}
  <Tombol type="submit">Simpan usaha</Tombol>
</form>
