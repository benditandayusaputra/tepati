<script lang="ts">
  import DaftarTutup from '#lib/features/jadwal/DaftarTutup.svelte';
  import JamMingguan from '#lib/features/jadwal/JamMingguan.svelte';
  import TandaTerima from '#lib/features/jadwal/TandaTerima.svelte';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  let failure = $derived(form && 'message' in form ? form : null);
  let savedSection = $derived(form && 'savedSection' in form ? form.savedSection : undefined);
  let editedDays = $derived(data.hours.upcoming?.days ?? data.hours.current);
</script>

<svelte:head>
  <title>Jadwal toko: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Jadwal toko</h1>
  <Tombol href="/app/jadwal/tutup">Umumkan tutup</Tombol>
</div>
<p class="mt-1 text-tinta-redup">Semua jam dalam zona {zoneLabel(data.store.timezone)}.</p>

{#if savedSection === 'hours'}
  <p
    role="status"
    class="mt-3 rounded-kontrol bg-hijau-lembut px-4 py-3 font-semibold text-cap-hijau"
  >
    Jam buka disimpan.
  </p>
{:else if savedSection === 'cancel'}
  <p
    role="status"
    class="mt-3 rounded-kontrol bg-hijau-lembut px-4 py-3 font-semibold text-cap-hijau"
  >
    Pengumuman tutup dibatalkan. Penitip mitra diberi tahu.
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
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <section aria-labelledby="jam-buka">
    <h2 id="jam-buka" class="mb-3 text-judul-kartu font-bold">Jam buka mingguan</h2>
    {#if data.hours.upcoming}
      <p class="mb-3 text-kecil font-semibold text-cap-kuning">
        Jam baru berlaku mulai {data.hours.upcoming.effective_from}.
      </p>
    {/if}
    <JamMingguan days={editedDays} errors={failure?.section === 'hours' ? failure.errors : {}} />
  </section>
  <section aria-labelledby="pengumuman">
    <h2 id="pengumuman" class="mb-3 text-judul-kartu font-bold">Pengumuman tutup</h2>
    <DaftarTutup
      closures={data.closures}
      timezone={data.store.timezone}
      emptyAction={{ label: 'Umumkan tutup', href: '/app/jadwal/tutup' }}
    />
    <TandaTerima receipts={data.receipts} timezone={data.store.timezone} />
  </section>
</div>
