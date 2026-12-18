<script lang="ts">
  import { WEEKDAYS } from '#lib/features/usaha/types.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import BarisHari from './BarisHari.svelte';
  import { dayModeOf, type DayMode } from './hours';
  import type { DayHours } from './types';

  interface Props {
    days: DayHours[];
    errors: Record<string, string>;
  }

  let { days, errors }: Props = $props();
  const ORDER = [1, 2, 3, 4, 5, 6, 0];
  const dayOf = (weekday: number) => days.find((day) => day.weekday === weekday);

  let modes = $derived(ORDER.map((weekday) => dayModeOf(dayOf(weekday))));
  let isAlwaysOpen = $derived(modes.every((mode) => mode === 'ALL_DAY'));

  function openAllDay() {
    modes = ORDER.map((): DayMode => 'ALL_DAY');
  }
</script>

<form method="POST" action="?/hours" class="flex flex-col gap-3">
  <div
    class="flex flex-wrap items-center justify-between gap-3 rounded-kartu bg-salinan-jastip p-4"
  >
    <div class="flex min-w-0 flex-[1_1_240px] items-center gap-3">
      <IkonTile name="jam" tone="jastip" />
      <div class="min-w-0">
        <p class="font-bold">Toko buka 24 jam?</p>
        <p class="text-kecil text-tinta-redup">Setel semua hari sekaligus, lalu simpan.</p>
      </div>
    </div>
    <Tombol variant="garis" type="button" onclick={openAllDay} disabled={isAlwaysOpen}>
      Buka 24 jam setiap hari
    </Tombol>
  </div>
  {#each ORDER as weekday, index (weekday)}
    <BarisHari
      {weekday}
      dayName={WEEKDAYS[weekday] ?? ''}
      day={dayOf(weekday)}
      bind:mode={() => modes[index] ?? 'CLOSED', (mode) => (modes = modes.with(index, mode))}
      error={errors[`days.${weekday}.open`] ?? errors[`days.${weekday}.receiving`]}
    />
  {/each}
  <p class="text-kecil text-tinta-redup">
    Kosongkan jam terima titipan bila sama dengan jam buka. Perubahan berlaku paling cepat besok.
  </p>
  <Tombol type="submit" class="self-start"><Ikon name="kalender" size={20} />Simpan jam buka</Tombol
  >
</form>
