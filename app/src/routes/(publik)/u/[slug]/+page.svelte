<script lang="ts">
  import { joinHref, whatsappHref } from '#lib/features/cari/search.ts';
  import DaftarFakta from '#lib/features/publik/DaftarFakta.svelte';
  import GaleriFoto from '#lib/features/publik/GaleriFoto.svelte';
  import KartuBagian from '#lib/features/publik/KartuBagian.svelte';
  import KartuProduk from '#lib/features/publik/KartuProduk.svelte';
  import KepalaProfil from '#lib/features/publik/KepalaProfil.svelte';
  import PetaTitik from '#lib/features/publik/PetaTitik.svelte';
  import {
    consignorFacts,
    joinedLabel,
    legalityOf,
    partnerLabel,
    photosOf,
  } from '#lib/features/publik/profil.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let profile = $derived(data.profile);
  let photos = $derived(photosOf(profile.photo_file_ids));
  let message = $derived(
    `Halo ${profile.name}, saya melihat produk Anda di Tepati dan ingin bekerja sama.`,
  );
  let inviteHref = $derived(
    data.isSignedIn
      ? whatsappHref(profile.whatsapp, message)
      : joinHref(`/u/${profile.slug}`, false),
  );
</script>

<svelte:head>
  <title>{profile.name}: Tepati</title>
  <meta name="description" content="{profile.name}, {profile.city_name}. {profile.description}" />
</svelte:head>

<div class="flex flex-col gap-6">
  <KepalaProfil
    kind="penitip"
    name={profile.name}
    subtitle="{profile.district}, {profile.city_name}"
    logoFileID={profile.logo_file_id}
    coverFileID={photos[0]}
    badges={legalityOf(profile)}
    stats={[
      { icon: 'keranjang', label: `${profile.products.length} produk` },
      { icon: 'mitra', label: partnerLabel(profile.partner_count) },
      { icon: 'kalender', label: joinedLabel(profile.joined_at) },
    ]}
  >
    {#snippet actions()}
      <Tombol href={inviteHref}><Ikon name="perjanjian" size={18} />Ajak kerja sama</Tombol>
      {#if profile.whatsapp && data.isSignedIn === false}
        <Tombol variant="garis" href={whatsappHref(profile.whatsapp, message)}>WhatsApp</Tombol>
      {/if}
    {/snippet}
  </KepalaProfil>

  <div class="grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
    <div class="flex min-w-0 flex-col gap-6">
      <KartuBagian id="tentang" title="Tentang usaha" icon="akun">
        <p>{profile.description || 'Penitip ini belum menulis deskripsi usaha.'}</p>
        {#if photos.length > 0}<GaleriFoto name={profile.name} photoIDs={photos} />{/if}
      </KartuBagian>
      <KartuBagian id="produk" title="Produk" icon="keranjang">
        {#if profile.products.length === 0}
          <p class="text-tinta-redup">Belum ada produk.</p>
        {:else}
          <ul class="grid grid-cols-2 gap-3 tablet:gap-4 desktop:grid-cols-3">
            {#each profile.products as product (product.sku)}
              <li><KartuProduk {product} href="/p/{profile.slug}/{product.sku}" /></li>
            {/each}
          </ul>
        {/if}
      </KartuBagian>
    </div>
    <div class="flex min-w-0 flex-col gap-6">
      <KartuBagian id="rincian" title="Rincian kerja sama" icon="perjanjian">
        <DaftarFakta facts={consignorFacts(profile)} />
      </KartuBagian>
      {#if profile.location}
        <KartuBagian id="lokasi" title="Lokasi perkiraan" icon="lokasi">
          <PetaTitik point={profile.location} kind="penitip" label={profile.name} />
          <p class="text-kecil text-tinta-redup">
            Titik dibulatkan untuk menjaga privasi alamat penitip.
          </p>
        </KartuBagian>
      {/if}
    </div>
  </div>
</div>
