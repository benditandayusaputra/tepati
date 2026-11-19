<script lang="ts">
  import { isServerFailure } from '#lib/domain/feedback.ts';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import KartuEdit from '#lib/features/akun/KartuEdit.svelte';
  import { ImageDraft, storedImageURL } from '#lib/features/berkas/draft.svelte.ts';
  import PilihGambar from '#lib/features/berkas/PilihGambar.svelte';
  import FotoToko from '#lib/features/usaha/FotoToko.svelte';
  import KelengkapanUsaha from '#lib/features/usaha/KelengkapanUsaha.svelte';
  import PilihLokasi from '#lib/features/usaha/PilihLokasi.svelte';
  import ProfilDasar from '#lib/features/usaha/ProfilDasar.svelte';
  import ProfilJastiper from '#lib/features/usaha/ProfilJastiper.svelte';
  import ProfilPenitip from '#lib/features/usaha/ProfilPenitip.svelte';
  import ProfilToko from '#lib/features/usaha/ProfilToko.svelte';
  import { ORGANIZATION_TYPE_LABELS, TYPE_PROFILE } from '#lib/features/usaha/types.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  const logo = new ImageDraft('ORG_LOGO');
  let organization = $derived(data.mine.organization);
  let typeLabel = $derived(ORGANIZATION_TYPE_LABELS[organization.type]);
  let typeProfile = $derived(TYPE_PROFILE[organization.type]);
  let failure = $derived(form && 'message' in form ? form : null);
  let baseValues = $derived({
    name: organization.name,
    description: organization.description,
    whatsapp: organization.whatsapp,
    address: organization.address,
    province_code: organization.province_code,
    city_code: organization.city_code,
    district: organization.district,
  });
  const errorsFor = (section: string) =>
    failure?.section === section ? (failure.errors as Record<string, string>) : {};
  const messageFor = (section: string) => {
    if (!failure || failure.section !== section || isServerFailure(failure)) return undefined;
    return errorsFor(section).location ?? failure.message;
  };
</script>

<svelte:head>
  <title>Profil usaha: Tepati</title>
</svelte:head>

<header
  class="flex items-center gap-4 rounded-panel bg-karbon-lembut/60 p-5 shadow-md shadow-tinta/10"
>
  <span
    class="grid size-16 flex-none place-items-center overflow-hidden rounded-kartu bg-lembar text-karbon shadow-md ring-4 shadow-tinta/10 ring-lembar"
  >
    {#if organization.logo_file_id}
      <img
        src={storedImageURL(organization.logo_file_id)}
        alt="Logo {organization.name}"
        width="64"
        height="64"
        class="size-full object-cover"
      />
    {:else}
      <Ikon name={typeProfile.icon} size={30} />
    {/if}
  </span>
  <div class="min-w-0">
    <h1 class="text-judul font-extrabold">{organization.name}</h1>
    <p class="mt-1 text-tinta-redup">
      {typeLabel}, {organization.city_name}, zona waktu
      {zoneLabel(organization.timezone)}
    </p>
  </div>
</header>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <div class="flex min-w-0 flex-col gap-6">
    <KartuEdit
      title="Profil dasar"
      caption="Logo, nama, kontak, alamat, dan titik lokasi usaha."
      icon="toko"
      action="?/base"
      success="Profil dasar disimpan."
      message={messageFor('base')}
      prepare={(formData) => logo.attach(formData, 'logo_file_id')}
      onReset={() => logo.reset()}
    >
      {#snippet children(isEditing)}
        <PilihGambar
          draft={logo}
          storedID={organization.logo_file_id}
          {isEditing}
          label="Logo"
          alt="Logo {organization.name}"
          icon={typeProfile.icon}
        />
        <ProfilDasar
          provinces={data.provinces}
          values={baseValues}
          errors={isEditing ? errorsFor('base') : {}}
        />
        <PilihLokasi location={organization.location} {isEditing} />
      {/snippet}
    </KartuEdit>
    {#if organization.type === 'STORE'}
      <FotoToko photoIDs={data.mine.photos} message={messageFor('photos')} />
    {/if}
  </div>
  <div class="flex min-w-0 flex-col gap-6">
    <KelengkapanUsaha
      mine={data.mine}
      listingError={failure?.section === 'listing' ? failure.message : undefined}
    />
    <KartuEdit
      title="Profil {typeLabel.toLowerCase()}"
      caption={typeProfile.caption}
      icon={typeProfile.icon}
      action="?/{typeProfile.section}"
      success="Profil {typeLabel.toLowerCase()} disimpan."
      message={messageFor(typeProfile.section)}
    >
      {#snippet children(isEditing)}
        {@const errors = isEditing ? errorsFor(typeProfile.section) : {}}
        {#if organization.type === 'STORE'}
          <ProfilToko profile={data.mine.store_profile} categories={data.categories} {errors} />
        {:else if organization.type === 'CONSIGNOR'}
          <ProfilPenitip profile={data.mine.consignor_profile} {errors} />
        {:else}
          <ProfilJastiper
            profile={data.mine.jastiper_profile}
            homeCityCode={organization.city_code}
            homeCityName={organization.city_name}
            categories={data.categories}
            {errors}
          />
        {/if}
      {/snippet}
    </KartuEdit>
    {#if organization.type !== 'STORE'}
      <section
        aria-labelledby="cara-bayar"
        class="rounded-kartu bg-lembar p-5 shadow-md shadow-tinta/10"
      >
        <div class="flex items-center gap-3">
          <IkonTile name="dompet" tone="jastip" />
          <h2 id="cara-bayar" class="text-judul-kartu font-bold">Cara bayar yang diterima</h2>
        </div>
        <p class="mt-2 text-kecil text-tinta-redup">
          Rekening dan QRIS baru masuk masa tenang 24 jam sebelum dipakai untuk pembayaran.
        </p>
        <Tombol class="mt-3" variant="garis" href="/app/usaha/pembayaran">Atur cara bayar</Tombol>
      </section>
    {/if}
  </div>
</div>
