<script lang="ts">
  import AmbilFoto from '#lib/features/berkas/AmbilFoto.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { OrganizationState } from './organization.svelte';
  import type { MyOrganization } from './types';

  interface Props {
    mine: MyOrganization;
    listingError?: string;
  }

  let { mine, listingError }: Props = $props();
  const state = new OrganizationState();
  let organization = $derived(mine.organization);
  let percent = $derived(
    Math.round((mine.completeness.done / Math.max(1, mine.completeness.total)) * 100),
  );
</script>

<section aria-labelledby="kelengkapan" class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="kelengkapan" class="text-judul-kartu font-bold">Kelengkapan profil</h2>
  <div class="mt-3 flex items-center gap-3">
    <progress
      class="h-2 w-full accent-cap-hijau"
      max={mine.completeness.total}
      value={mine.completeness.done}
      aria-label="Kelengkapan profil {percent} persen"
    ></progress>
    <span class="font-mono text-kecil font-semibold">{percent}%</span>
  </div>
  {#if mine.completeness.missing.length > 0}
    <p class="mt-2 text-kecil text-tinta-redup">
      Belum diisi: {mine.completeness.missing.join(', ')}.
    </p>
  {/if}

  <div class="mt-4 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
    <Tombol variant="garis" isBusy={state.isBusy} onclick={() => state.useCurrentLocation()}>
      {organization.location ? 'Perbarui lokasi' : 'Gunakan lokasi saya'}
    </Tombol>
    <AmbilFoto label="Ganti logo" purpose="ORG_LOGO" onUploaded={(id) => state.setLogo(id)} />
    {#if organization.type === 'STORE'}
      <AmbilFoto
        label="Tambah foto toko"
        purpose="ORG_PHOTO"
        onUploaded={(id) => state.addPhoto(id)}
      />
    {/if}
  </div>
  {#if state.message}
    <p role="status" class="mt-3 text-kecil font-semibold text-cap-hijau">{state.message}</p>
  {/if}
  {#if state.error}
    <p role="alert" class="mt-3 text-kecil font-semibold text-cap-merah">{state.error}</p>
  {/if}

  <form method="POST" action="?/listing" class="mt-4 flex flex-col gap-2">
    <input type="hidden" name="is_listed" value={String(!organization.is_listed)} />
    <p class="text-kecil">
      {organization.is_listed ? 'Usaha tampil di direktori.' : 'Usaha belum tampil di direktori.'}
    </p>
    {#if !organization.is_listed && mine.listing_blockers.length > 0}
      <p class="text-kecil text-tinta-redup">
        Supaya bisa tampil, lengkapi: {mine.listing_blockers.join(', ')}.
      </p>
    {/if}
    {#if listingError}
      <p role="alert" class="text-kecil font-semibold text-cap-merah">{listingError}</p>
    {/if}
    <Tombol type="submit" variant={organization.is_listed ? 'garis' : 'utama'}>
      {organization.is_listed ? 'Sembunyikan dari direktori' : 'Tampilkan di direktori'}
    </Tombol>
  </form>
</section>
