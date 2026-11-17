<script lang="ts">
  import { percentLabel } from '#lib/domain/consignment.ts';
  import { formatDateInZone } from '#lib/domain/zones.ts';
  import JamBuka from '#lib/features/publik/JamBuka.svelte';
  import { STORE_KINDS } from '#lib/features/usaha/types.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let store = $derived(data.store);
  let profile = $derived(data.profile);
  let statusText = $derived.by(() => {
    if (store.status === 'OPEN') return 'Buka';
    if (store.status === 'CLOSED_TODAY') return 'Tutup hari ini';
    const reopen = store.reopen_on
      ? formatDateInZone(`${store.reopen_on}T12:00:00Z`, store.timezone)
      : '';
    return `Tutup sementara sampai ${reopen}`;
  });
  let commission = $derived(
    profile.commission_min_bps === null || profile.commission_max_bps === null
      ? ''
      : `Komisi ${percentLabel(profile.commission_min_bps)} sampai ${percentLabel(profile.commission_max_bps)}`,
  );
</script>

<svelte:head>
  <title>{profile.name}: Tepati</title>
  <meta name="description" content="{profile.name}, {profile.city_name}. {profile.description}" />
</svelte:head>

<div class="grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
  <section class="flex flex-col gap-3 rounded-kartu bg-lembar p-6">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-judul font-extrabold">{profile.name}</h1>
        <p class="text-tinta-redup">
          {STORE_KINDS[profile.store_kind] ?? 'Toko'}, {profile.district}, {profile.city_name}
        </p>
      </div>
      {#if store.status === 'OPEN'}
        <Cap text="BUKA" label="Toko buka" color="hijau" />
      {:else}
        <Cap text="TUTUP" label="Toko tutup" color="merah" />
      {/if}
    </div>
    <p class="text-[17px] font-semibold" role="status">{statusText}</p>
    {#if profile.description}<p>{profile.description}</p>{/if}
    <p class="text-kecil text-tinta-redup">{profile.address}</p>
  </section>
  <section aria-labelledby="jam-buka" class="flex flex-col gap-3 rounded-kartu bg-lembar p-6">
    <h2 id="jam-buka" class="text-judul-kartu font-bold">Jam buka</h2>
    <JamBuka hours={store.hours} />
  </section>
  <section
    aria-labelledby="syarat-titip"
    class="flex flex-col gap-2 rounded-kartu bg-lembar p-6 laptop:col-span-2"
  >
    <h2 id="syarat-titip" class="text-judul-kartu font-bold">Menerima titipan</h2>
    <p>{profile.categories.length > 0 ? profile.categories.join(', ') : 'Semua kategori.'}</p>
    {#if commission}<p class="text-kecil">{commission}</p>{/if}
    {#if profile.requirements}<p class="text-kecil text-tinta-redup">{profile.requirements}</p>{/if}
  </section>
</div>
