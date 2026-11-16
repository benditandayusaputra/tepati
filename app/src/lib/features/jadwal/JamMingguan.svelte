<script lang="ts">
  import { minutesToClock } from '#lib/domain/zones.ts';
  import { WEEKDAYS } from '#lib/features/usaha/types.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { DayHours, TimeRange } from './types';

  interface Props {
    days: DayHours[];
    errors: Record<string, string>;
  }

  let { days, errors }: Props = $props();
  const ORDER = [1, 2, 3, 4, 5, 6, 0];
  const clockOf = (ranges: TimeRange[] | undefined, edge: 'start' | 'end') => {
    const range = ranges?.[0];
    return range ? minutesToClock(range[edge]).replace('.', ':') : '';
  };
  const dayOf = (weekday: number) => days.find((day) => day.weekday === weekday);
</script>

<form method="POST" action="?/hours" class="flex flex-col gap-3">
  {#each ORDER as weekday (weekday)}
    {@const day = dayOf(weekday)}
    <fieldset
      class="grid grid-cols-[minmax(0,1fr)] gap-2 rounded-kontrol border-[1.5px] border-garis-isian p-3 tablet:grid-cols-[120px_minmax(0,1fr)_minmax(0,1fr)]"
    >
      <legend class="sr-only">{WEEKDAYS[weekday]}</legend>
      <label class="flex min-h-11 items-center gap-3 font-bold">
        <input
          type="checkbox"
          name="day{weekday}_is_open"
          checked={(day?.open.length ?? 0) > 0}
          class="size-5 accent-karbon"
        />
        {WEEKDAYS[weekday]}
      </label>
      <div class="flex items-center gap-2">
        <label class="text-kecil" for="buka-{weekday}">Buka</label>
        <input
          id="buka-{weekday}"
          type="time"
          name="day{weekday}_open_start"
          value={clockOf(day?.open, 'start')}
          class="min-h-11 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-2"
          aria-label="Jam buka {WEEKDAYS[weekday]}"
        />
        <input
          type="time"
          name="day{weekday}_open_end"
          value={clockOf(day?.open, 'end')}
          class="min-h-11 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-2"
          aria-label="Jam tutup {WEEKDAYS[weekday]}"
        />
      </div>
      <div class="flex items-center gap-2">
        <label class="text-kecil" for="terima-{weekday}">Terima titipan</label>
        <input
          id="terima-{weekday}"
          type="time"
          name="day{weekday}_receiving_start"
          value={clockOf(day?.receiving, 'start')}
          class="min-h-11 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-2"
          aria-label="Mulai terima titipan {WEEKDAYS[weekday]}"
        />
        <input
          type="time"
          name="day{weekday}_receiving_end"
          value={clockOf(day?.receiving, 'end')}
          class="min-h-11 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-2"
          aria-label="Selesai terima titipan {WEEKDAYS[weekday]}"
        />
      </div>
      {#if errors[`days.${weekday}.open`] || errors[`days.${weekday}.receiving`]}
        <p class="text-[13px] font-semibold text-cap-merah tablet:col-span-3">
          {errors[`days.${weekday}.open`] ?? errors[`days.${weekday}.receiving`]}
        </p>
      {/if}
    </fieldset>
  {/each}
  <p class="text-kecil text-tinta-redup">
    Kosongkan jam terima bila sama dengan jam buka. Perubahan berlaku paling cepat besok.
  </p>
  <Tombol type="submit">Simpan jam buka</Tombol>
</form>
