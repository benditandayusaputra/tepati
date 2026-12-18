<script lang="ts">
  import { CLOSURE_KIND_LABELS } from '#lib/features/jadwal/types.ts';
  import { formatDateInZone, minutesToClock, zoneLabel } from '#lib/domain/zones.ts';
  import type { TimeRange } from '#lib/features/jadwal/types.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let calendar = $derived(data.calendar);

  const rangesText = (ranges: TimeRange[]) =>
    ranges
      .map((range) => `${minutesToClock(range.start)} sampai ${minutesToClock(range.end)}`)
      .join(', ');
</script>

<svelte:head>
  <title>Kalender {calendar.store_name}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Kalender {calendar.store_name}</h1>
<p class="mt-1 text-tinta-redup">
  14 hari ke depan, jam dalam zona {zoneLabel(calendar.timezone)}.
</p>

<ol
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2 laptop:grid-cols-[repeat(auto-fit,minmax(220px,1fr))]"
>
  {#each calendar.days as day (day.date)}
    <li
      class="rounded-kartu p-4 shadow-lembar {day.is_closed_all_day || day.open.length === 0
        ? 'bg-salinan-jual'
        : 'bg-lembar'}"
    >
      <p class="font-bold">{formatDateInZone(`${day.date}T12:00:00Z`, calendar.timezone)}</p>
      {#if day.is_closed_all_day}
        <p class="font-bold text-cap-merah italic">TUTUP</p>
      {:else if day.open.length === 0}
        <p class="font-bold text-cap-kuning italic">LIBUR</p>
      {:else}
        <p class="text-kecil">Buka {rangesText(day.open)}</p>
        <p class="text-kecil text-tinta-redup">Terima titipan {rangesText(day.receiving)}</p>
      {/if}
      {#each day.closures as number (number)}
        {@const closure = calendar.closures[number]}
        {#if closure}
          <p class="mt-1 text-kecil">
            <span class="font-mono">{number}</span>, {CLOSURE_KIND_LABELS[
              closure.kind
            ]}{#if closure.reason}: {closure.reason}{/if}
          </p>
        {/if}
      {/each}
    </li>
  {/each}
</ol>
