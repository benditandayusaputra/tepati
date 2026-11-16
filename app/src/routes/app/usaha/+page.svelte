<script lang="ts">
  import KelengkapanUsaha from '#lib/features/usaha/KelengkapanUsaha.svelte';
  import ProfilDasar from '#lib/features/usaha/ProfilDasar.svelte';
  import ProfilJastiper from '#lib/features/usaha/ProfilJastiper.svelte';
  import ProfilPenitip from '#lib/features/usaha/ProfilPenitip.svelte';
  import ProfilToko from '#lib/features/usaha/ProfilToko.svelte';
  import { ORGANIZATION_TYPE_LABELS } from '#lib/features/usaha/types.ts';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  let organization = $derived(data.mine.organization);
  let failure = $derived(form && 'message' in form ? form : null);
  let errors: Record<string, string> = $derived(failure?.errors ?? {});
  let failedSection = $derived(failure?.section);
  let savedSection = $derived(form && 'savedSection' in form ? form.savedSection : undefined);
  let baseValues: Record<string, string> = $derived(
    failedSection === 'base' && failure?.values
      ? failure.values
      : {
          name: organization.name,
          description: organization.description,
          whatsapp: organization.whatsapp,
          address: organization.address,
          province_code: organization.province_code,
          city_code: organization.city_code,
          district: organization.district,
        },
  );
  const errorsFor = (section: string) => (failedSection === section ? errors : {});
</script>

<svelte:head>
  <title>Profil usaha: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">{organization.name}</h1>
<p class="mt-1 text-tinta-redup">
  {ORGANIZATION_TYPE_LABELS[organization.type]}, {organization.city_name}, zona waktu
  {zoneLabel(organization.timezone)}
</p>

{#if savedSection}
  <p
    role="status"
    class="mt-3 rounded-kontrol bg-hijau-lembut px-4 py-3 font-semibold text-cap-hijau"
  >
    Perubahan disimpan.
  </p>
{/if}
{#if failure}
  <p
    role="alert"
    class="mt-3 rounded-kontrol bg-salinan-jual px-4 py-3 font-semibold text-cap-merah"
  >
    {failure.message}
  </p>
{/if}

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]"
>
  <div class="flex flex-col gap-6">
    <KelengkapanUsaha
      mine={data.mine}
      listingError={failedSection === 'listing' ? failure?.message : undefined}
    />
    {#if organization.type !== 'STORE'}
      <section aria-labelledby="cara-bayar" class="rounded-kartu bg-lembar p-5 shadow-lembar">
        <h2 id="cara-bayar" class="text-judul-kartu font-bold">Cara bayar yang diterima</h2>
        <p class="mt-1 text-kecil text-tinta-redup">
          Rekening dan QRIS baru masuk masa tenang 24 jam sebelum dipakai untuk pembayaran.
        </p>
        <Tombol class="mt-3" variant="garis" href="/app/usaha/pembayaran">Atur cara bayar</Tombol>
      </section>
    {/if}
    <section aria-labelledby="profil-tipe" class="rounded-kartu bg-lembar p-5 shadow-lembar">
      <h2 id="profil-tipe" class="mb-4 text-judul-kartu font-bold">
        Profil {ORGANIZATION_TYPE_LABELS[organization.type].toLowerCase()}
      </h2>
      {#if organization.type === 'STORE'}
        <ProfilToko
          profile={data.mine.store_profile}
          categories={data.categories}
          errors={errorsFor('store')}
        />
      {:else if organization.type === 'CONSIGNOR'}
        <ProfilPenitip profile={data.mine.consignor_profile} errors={errorsFor('consignor')} />
      {:else}
        <ProfilJastiper
          profile={data.mine.jastiper_profile}
          homeCityCode={organization.city_code}
          homeCityName={organization.city_name}
          categories={data.categories}
          errors={errorsFor('jastiper')}
        />
      {/if}
    </section>
  </div>
  <section aria-labelledby="profil-dasar" class="rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="profil-dasar" class="mb-4 text-judul-kartu font-bold">Profil dasar</h2>
    <form method="POST" action="?/base" class="flex flex-col gap-4">
      <ProfilDasar provinces={data.provinces} values={baseValues} errors={errorsFor('base')} />
      <Tombol type="submit">Simpan profil dasar</Tombol>
    </form>
  </section>
</div>
