<script lang="ts">
  import DetailMitra from '#lib/features/cari/DetailMitra.svelte';
  import KartuGaleri from '#lib/features/cari/KartuGaleri.svelte';
  import { sessionListingOf } from '#lib/features/cari/listing.ts';
  import { whatsappHref } from '#lib/features/cari/search.ts';
  import type { Listing } from '#lib/features/cari/types.ts';
  import BagikanTautan from '#lib/features/jastip/BagikanTautan.svelte';
  import DaftarUlasan from '#lib/features/jastip/DaftarUlasan.svelte';
  import { RATING_SCALE, ratingValue, trustLabel } from '#lib/features/jastip/labels.ts';
  import GaleriFoto from '#lib/features/publik/GaleriFoto.svelte';
  import KartuBagian from '#lib/features/publik/KartuBagian.svelte';
  import KepalaProfil from '#lib/features/publik/KepalaProfil.svelte';
  import PetaTitik from '#lib/features/publik/PetaTitik.svelte';
  import { joinedLabel, photosOf } from '#lib/features/publik/profil.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let profile = $derived(data.profile);
  let photos = $derived(photosOf(profile.photo_file_ids));
  let listings = $derived(
    profile.sessions.map((session) =>
      sessionListingOf(session, { isSignedIn: data.isSignedIn, categoryNames: {} }),
    ),
  );
  let rating = $derived(
    profile.rating
      ? `${ratingValue(profile.rating.average_tenths)} dari ${RATING_SCALE}`
      : 'Belum ada ulasan',
  );
  let selected: Listing | null = $state(null);
  let isDetailOpen = $state(false);

  function open(listing: Listing) {
    selected = listing;
    isDetailOpen = true;
  }
</script>

<svelte:head>
  <title>{profile.name}: Tepati</title>
  <meta name="description" content="{profile.name}, jastiper dari {profile.city_name}." />
</svelte:head>

<div class="flex flex-col gap-6">
  <KepalaProfil
    kind="jastip"
    name={profile.name}
    subtitle="Jastiper dari {profile.city_name}"
    logoFileID={profile.logo_file_id}
    coverFileID={photos[0]}
    badges={[`Tingkat ${profile.tier}`]}
    stats={[
      { icon: 'tas', label: `${profile.sessions.length} sesi terbuka` },
      { icon: 'bintang', label: rating },
      { icon: 'kalender', label: joinedLabel(profile.joined_at) },
    ]}
  >
    {#snippet actions()}
      <Tombol href="#sesi-jastiper">Lihat sesi terbuka</Tombol>
      {#if profile.whatsapp}
        <Tombol
          variant="garis"
          href={whatsappHref(
            profile.whatsapp,
            `Halo ${profile.name}, saya melihat sesi Anda di Tepati.`,
          )}>WhatsApp</Tombol
        >
      {/if}
    {/snippet}
  </KepalaProfil>

  {#if profile.is_frozen}
    <p role="alert" class="rounded-kontrol bg-salinan-jual p-4 font-semibold text-cap-merah">
      Sesi jastiper ini dibekukan sementara. Ada pengembalian dana lewat tempo.
    </p>
  {/if}

  <div class="grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
    <div class="flex min-w-0 flex-col gap-6">
      <KartuBagian id="tentang" title="Tentang jastiper" icon="akun">
        <p>{profile.bio || 'Jastiper ini belum menulis perkenalan.'}</p>
        <p class="rounded-kontrol bg-salinan-jastip p-3 text-kecil font-semibold">
          {trustLabel(profile.trust_limit, profile.trust_held)}
        </p>
        {#if photos.length > 0}<GaleriFoto name={profile.name} photoIDs={photos} />{/if}
      </KartuBagian>
      <KartuBagian id="sesi-jastiper" title="Sesi terbuka" icon="tas">
        {#if listings.length === 0}
          <p class="text-tinta-redup">Belum ada sesi terbuka.</p>
        {:else}
          <ul class="grid grid-cols-[minmax(0,1fr)] gap-4 hp:grid-cols-2">
            {#each listings as listing, index (listing.id)}
              <li class="flex"><KartuGaleri {listing} number={index + 1} onOpen={open} /></li>
            {/each}
          </ul>
        {/if}
      </KartuBagian>
      <DaftarUlasan rating={profile.rating} reviews={profile.reviews} />
    </div>
    <div class="flex min-w-0 flex-col gap-6">
      <KartuBagian id="lokasi" title="Lokasi jastiper" icon="lokasi">
        <PetaTitik point={profile.location} kind="jastip" label={profile.name} />
      </KartuBagian>
      <BagikanTautan
        path="/j/{profile.slug}"
        text="Lihat jastiper {profile.name} di Tepati:"
        heading="Bagikan profil"
      />
    </div>
  </div>
</div>

<DetailMitra listing={selected} bind:isOpen={isDetailOpen} />
