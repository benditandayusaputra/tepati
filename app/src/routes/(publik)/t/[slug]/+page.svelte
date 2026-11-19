<script lang="ts">
  import { formatDateInZone } from '#lib/domain/zones.ts';
  import { joinHref, whatsappHref } from '#lib/features/cari/search.ts';
  import DaftarFakta from '#lib/features/publik/DaftarFakta.svelte';
  import GaleriFoto from '#lib/features/publik/GaleriFoto.svelte';
  import JamBuka from '#lib/features/publik/JamBuka.svelte';
  import KartuBagian from '#lib/features/publik/KartuBagian.svelte';
  import KepalaProfil from '#lib/features/publik/KepalaProfil.svelte';
  import PetaTitik from '#lib/features/publik/PetaTitik.svelte';
  import { joinedLabel, partnerLabel, photosOf, storeFacts } from '#lib/features/publik/profil.ts';
  import { STORE_KINDS } from '#lib/features/usaha/types.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let store = $derived(data.store);
  let profile = $derived(data.profile);
  let photos = $derived(photosOf(profile.photo_file_ids));
  let statusText = $derived.by(() => {
    if (store.status === 'OPEN') return 'Buka';
    if (store.status === 'CLOSED_TODAY') return 'Tutup hari ini';
    const reopen = store.reopen_on
      ? formatDateInZone(`${store.reopen_on}T12:00:00Z`, store.timezone)
      : '';
    return `Tutup sementara sampai ${reopen}`;
  });
  let proposalHref = $derived(
    joinHref(
      `/app/ajuan/baru?toko=${profile.id}&nama=${encodeURIComponent(profile.name)}`,
      data.isSignedIn,
    ),
  );
  let message = $derived(
    `Halo ${profile.name}, saya melihat toko Anda di Tepati dan ingin menitipkan produk.`,
  );
</script>

<svelte:head>
  <title>{profile.name}: Tepati</title>
  <meta name="description" content="{profile.name}, {profile.city_name}. {profile.description}" />
</svelte:head>

<div class="flex flex-col gap-6">
  <KepalaProfil
    kind="toko"
    name={profile.name}
    subtitle="{STORE_KINDS[profile.store_kind] ?? 'Toko'}, {profile.district}, {profile.city_name}"
    logoFileID={profile.logo_file_id}
    coverFileID={photos[0]}
    badges={profile.categories.slice(0, 3)}
    stats={[
      { icon: 'jam', label: statusText },
      { icon: 'mitra', label: partnerLabel(profile.partner_count) },
      { icon: 'kalender', label: joinedLabel(profile.joined_at) },
    ]}
  >
    {#snippet actions()}
      <Tombol href={proposalHref}><Ikon name="perjanjian" size={18} />Ajukan kerja sama</Tombol>
      {#if profile.whatsapp}
        <Tombol variant="garis" href={whatsappHref(profile.whatsapp, message)}>WhatsApp</Tombol>
      {/if}
    {/snippet}
  </KepalaProfil>

  <div class="grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
    <div class="flex min-w-0 flex-col gap-6">
      <KartuBagian id="tentang" title="Tentang toko" icon="toko">
        <p>{profile.description || 'Toko ini belum menulis deskripsi.'}</p>
        {#if photos.length > 0}<GaleriFoto name={profile.name} photoIDs={photos} />{/if}
      </KartuBagian>
      <KartuBagian id="syarat-titip" title="Menerima titipan" icon="perjanjian">
        <DaftarFakta facts={storeFacts(profile)} />
        {#if profile.requirements}
          <p class="rounded-kontrol bg-kanvas p-3 text-kecil">
            <span class="font-semibold">Syarat dari toko:</span>
            {profile.requirements}
          </p>
        {/if}
      </KartuBagian>
    </div>
    <div class="flex min-w-0 flex-col gap-6">
      <KartuBagian id="jam-buka" title="Jam buka" icon="kalender">
        <div class="flex items-center justify-between gap-3">
          <p class="text-[17px] font-semibold" role="status">{statusText}</p>
          {#if store.status === 'OPEN'}
            <Cap text="BUKA" label="Toko buka" color="hijau" />
          {:else}
            <Cap text="TUTUP" label="Toko tutup" color="merah" />
          {/if}
        </div>
        <JamBuka hours={store.hours} />
      </KartuBagian>
      {#if profile.location}
        <KartuBagian id="lokasi" title="Lokasi" icon="lokasi">
          <PetaTitik point={profile.location} kind="toko" label={profile.name} />
          {#if profile.address}<p class="text-kecil text-tinta-redup">{profile.address}</p>{/if}
        </KartuBagian>
      {/if}
    </div>
  </div>
</div>
