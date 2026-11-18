<script lang="ts">
  import '#lib/ui/ilustrasi/animasi.css';
  import DaftarTutup from '#lib/features/jadwal/DaftarTutup.svelte';
  import JamMingguan from '#lib/features/jadwal/JamMingguan.svelte';
  import TandaTerima from '#lib/features/jadwal/TandaTerima.svelte';
  import { dayModeOf, hoursSummary } from '#lib/features/jadwal/hours.ts';
  import { zoneLabel } from '#lib/domain/zones.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data, form }: PageProps = $props();
  let failure = $derived(form && 'message' in form ? form : null);
  let savedSection = $derived(form && 'savedSection' in form ? form.savedSection : undefined);
  let editedDays = $derived(data.hours.upcoming?.days ?? data.hours.current);
  let summary = $derived(
    hoursSummary(
      [0, 1, 2, 3, 4, 5, 6].map((weekday) =>
        dayModeOf(data.hours.current.find((day) => day.weekday === weekday)),
      ),
    ),
  );
  let activeClosures = $derived(data.closures.filter((closure) => !closure.cancelled_at).length);
</script>

<svelte:head>
  <title>Jadwal toko: Tepati</title>
</svelte:head>

<section
  class="grid grid-cols-[minmax(0,1fr)] items-center gap-6 rounded-panel bg-lembar p-[clamp(20px,4vw,32px)] shadow-lembar tablet:grid-cols-[minmax(0,1fr)_minmax(0,240px)]"
>
  <div class="flex flex-col items-start gap-3">
    <h1 class="text-judul font-extrabold">Jadwal toko</h1>
    <p class="text-tinta-redup">
      Atur jam buka dan jam terima titipan, lalu umumkan bila toko tutup. Semua jam dalam zona {zoneLabel(
        data.store.timezone,
      )}.
    </p>
    <ul class="flex flex-wrap gap-2 text-kecil font-semibold">
      <li
        class="inline-flex items-center gap-2 rounded-kontrol bg-karbon-lembut px-3 py-2 text-karbon"
      >
        <Ikon name="jam" size={18} />{summary}
      </li>
      <li
        class="inline-flex items-center gap-2 rounded-kontrol bg-karbon-lembut px-3 py-2 text-karbon"
      >
        <Ikon name="toko-tutup" size={18} />{activeClosures} pengumuman tutup
      </li>
    </ul>
    <Tombol href="/app/jadwal/tutup"><Ikon name="toko-tutup" size={20} />Umumkan tutup</Tombol>
  </div>
  <div class="mx-auto w-full max-w-60"><Ilustrasi id="IL-03" isDecorative /></div>
</section>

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
    <h2 id="jam-buka" class="mb-3 flex items-center gap-2 text-judul-kartu font-bold">
      <Ikon name="kalender" size={22} />Jam buka mingguan
    </h2>
    {#if data.hours.upcoming}
      <p class="mb-3 text-kecil font-semibold text-cap-kuning">
        Jam baru berlaku mulai {data.hours.upcoming.effective_from}.
      </p>
    {/if}
    <JamMingguan days={editedDays} errors={failure?.section === 'hours' ? failure.errors : {}} />
  </section>
  <section aria-labelledby="pengumuman">
    <h2 id="pengumuman" class="mb-3 flex items-center gap-2 text-judul-kartu font-bold">
      <Ikon name="lonceng" size={22} />Pengumuman tutup
    </h2>
    <DaftarTutup
      closures={data.closures}
      timezone={data.store.timezone}
      emptyAction={{ label: 'Umumkan tutup', href: '/app/jadwal/tutup' }}
    />
    <TandaTerima receipts={data.receipts} timezone={data.store.timezone} />
  </section>
</div>
