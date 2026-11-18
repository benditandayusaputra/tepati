<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { shoppingPlaces, shoppingTotals } from '#lib/features/jastip/belanja.ts';
  import GrupBelanja from '#lib/features/jastip/GrupBelanja.svelte';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let view = $derived(data.shopping);
  let session = $derived(view.session);
  let places = $derived(shoppingPlaces(view.lines));
  let totals = $derived(shoppingTotals(view.lines));
  let timezone = $derived(session.timezone);
</script>

<svelte:head>
  <title>Belanja {session.title}: Tepati</title>
</svelte:head>

<div class="flex flex-col gap-6">
  <div>
    <h1 class="text-judul font-extrabold">Belanja {session.title}</h1>
    <p class="mt-1 max-w-[60ch] text-tinta-redup angka">
      Jadwal belanja {formatDateTimeInZone(session.shop_start, timezone)} sampai
      {formatDateTimeInZone(session.shop_end, timezone)}.
    </p>
    {#if !view.is_recording_open}
      <p class="mt-1 max-w-[60ch] text-kecil font-semibold">
        Nota Belanja bisa dicatat mulai 24 jam sebelum belanja sampai 48 jam setelah selesai
        belanja.
      </p>
    {/if}
  </div>
  <dl
    class="grid grid-cols-2 gap-2.5 hp:grid-cols-3 [&>:first-child]:col-span-2 hp:[&>:first-child]:col-span-1"
  >
    <KartuKpi
      label="Barang dipesan"
      value={String(totals.ordered)}
      caption="Tanpa pesanan yang menunggu pembayaran awal"
    />
    <KartuKpi label="Sudah terbeli" value={String(totals.bought)} />
    <KartuKpi label="Belum diputuskan" value="{totals.open} baris" />
  </dl>
  {#each places as place (place.place)}
    <GrupBelanja
      {place}
      sessionCode={session.code}
      isRecordingOpen={view.is_recording_open}
      {timezone}
    />
  {:else}
    <KeadaanKosong illustration="IL-11" message="Belum ada pesanan aktif di sesi ini." />
  {/each}
</div>
