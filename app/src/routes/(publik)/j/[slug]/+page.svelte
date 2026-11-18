<script lang="ts">
  import BagikanTautan from '#lib/features/jastip/BagikanTautan.svelte';
  import DaftarUlasan from '#lib/features/jastip/DaftarUlasan.svelte';
  import { trustLabel } from '#lib/features/jastip/labels.ts';
  import KartuSesi from '#lib/features/publik/KartuSesi.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let profile = $derived(data.profile);
</script>

<svelte:head>
  <title>{profile.name}: Tepati</title>
  <meta name="description" content="{profile.name}, jastiper dari {profile.city_name}." />
</svelte:head>

<div class="flex flex-col gap-5">
  <section class="flex flex-col gap-2 rounded-kartu bg-lembar p-6">
    <h1 class="text-judul font-extrabold">{profile.name}</h1>
    <p class="text-tinta-redup">Jastiper tingkat {profile.tier} dari {profile.city_name}</p>
    {#if profile.bio}<p>{profile.bio}</p>{/if}
    <p class="text-kecil">{trustLabel(profile.trust_limit, profile.trust_held)}</p>
    {#if profile.is_frozen}
      <p role="alert" class="font-semibold text-cap-merah">
        Sesi jastiper ini dibekukan sementara. Ada pengembalian dana lewat tempo.
      </p>
    {/if}
  </section>
  <section aria-labelledby="sesi-jastiper">
    <h2 id="sesi-jastiper" class="text-judul-kartu font-bold">Sesi terbuka</h2>
    <ul class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
      {#each profile.sessions as session (session.id)}
        <KartuSesi {session} />
      {:else}
        <li class="rounded-kartu bg-lembar p-4 text-tinta-redup">Belum ada sesi terbuka.</li>
      {/each}
    </ul>
  </section>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
    <DaftarUlasan rating={profile.rating} reviews={profile.reviews} />
    <BagikanTautan
      path="/j/{profile.slug}"
      text="Lihat jastiper {profile.name} di Tepati:"
      heading="Bagikan profil"
    />
  </div>
</div>
