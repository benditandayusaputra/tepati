<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import type { TileTone } from '#lib/ui/types.ts';
  import RentangJam from './RentangJam.svelte';
  import { DAY_MODE_LABELS, type DayMode } from './hours';
  import type { DayHours } from './types';

  interface Props {
    weekday: number;
    dayName: string;
    day: DayHours | undefined;
    mode: DayMode;
    error?: string;
  }

  let { weekday, dayName, day, mode = $bindable(), error }: Props = $props();

  const MODES = Object.entries(DAY_MODE_LABELS) as [DayMode, string][];
  const TILES: Record<DayMode, { icon: IconName; tone: TileTone }> = {
    CLOSED: { icon: 'toko-tutup', tone: 'masalah' },
    HOURS: { icon: 'toko', tone: 'umum' },
    ALL_DAY: { icon: 'jam', tone: 'jastip' },
  };
</script>

<fieldset class="rounded-kartu bg-lembar p-4 shadow-lembar">
  <legend class="sr-only">{dayName}</legend>
  <div class="flex flex-wrap items-center gap-3">
    <IkonTile name={TILES[mode].icon} tone={TILES[mode].tone} />
    <p aria-hidden="true" class="min-w-16 flex-1 font-bold">{dayName}</p>
    <div class="flex flex-wrap gap-1 rounded-kontrol bg-kanvas p-1">
      {#each MODES as [value, label] (value)}
        <label
          class="inline-flex min-h-11 cursor-pointer items-center rounded-kontrol px-3 text-kecil font-semibold text-tinta-redup has-checked:bg-lembar has-checked:text-tinta has-checked:shadow-lembar has-focus-visible:outline-3 has-focus-visible:outline-karbon"
        >
          <input type="radio" name="day{weekday}_mode" {value} bind:group={mode} class="sr-only" />
          {label}
        </label>
      {/each}
    </div>
  </div>
  {#if mode !== 'CLOSED'}
    <div class="mt-4 grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-2">
      {#if mode === 'HOURS'}
        <RentangJam
          caption="Jam buka"
          name="day{weekday}_open"
          range={day?.open[0]}
          startLabel="Jam buka {dayName}"
          endLabel="Jam tutup {dayName}"
        />
      {:else}
        <p
          class="flex items-center gap-2 self-end rounded-kontrol bg-salinan-jastip p-3 text-kecil"
        >
          <span class="text-cap-kuning"><Ikon name="jam" size={20} /></span>
          Buka sepanjang hari, pukul 00.00 sampai 24.00.
        </p>
      {/if}
      <RentangJam
        caption="Terima titipan"
        name="day{weekday}_receiving"
        range={day?.receiving[0]}
        startLabel="Mulai terima titipan {dayName}"
        endLabel="Selesai terima titipan {dayName}"
      />
    </div>
  {/if}
  {#if error}
    <p class="mt-2 text-[13px] font-semibold text-cap-merah">{error}</p>
  {/if}
</fieldset>
