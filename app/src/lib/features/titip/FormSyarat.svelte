<script lang="ts">
  import { minutesToClock, clockToMinutes } from '#lib/domain/zones.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import { RHYTHM_LABELS, SCHEDULE_LABELS, optionsOf } from './labels';
  import { withSchedule } from './schedule';
  import type { Terms } from './types';

  interface Props {
    terms: Terms;
    errors: Record<string, string>;
    purpose?: 'ajuan' | 'tawar';
  }

  let { terms = $bindable(), errors, purpose = 'ajuan' }: Props = $props();
  let showsCutoffs = $derived(purpose === 'ajuan');

  const WEEKDAYS = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab'];
  const CUTOFFS = [
    ...[12, 13, 14, 15, 16, 17, 18, 19, 20].map((hour) => ({
      value: `1-${hour * 60}`,
      label: `H-1 pukul ${hour}.00`,
    })),
    { value: '2-1020', label: 'H-2 pukul 17.00' },
  ];

  const DAILY_CUTOFFS = Array.from({ length: 24 }, (_, hour) => ({
    value: String(hour * 60),
    label: `Pukul ${minutesToClock(hour * 60)}`,
  }));

  let cutoff = $derived(`${terms.notice_cutoff_days}-${terms.notice_cutoff_minutes}`);

  function setCutoff(event: Event & { currentTarget: HTMLSelectElement }) {
    const [days = '1', minutes = '1020'] = event.currentTarget.value.split('-');
    terms.notice_cutoff_days = Number(days);
    terms.notice_cutoff_minutes = Number(minutes);
  }

  function toggleWeekday(weekday: number) {
    const days = terms.standing_weekdays.includes(weekday)
      ? terms.standing_weekdays.filter((day) => day !== weekday)
      : [...terms.standing_weekdays, weekday].sort();
    terms.standing_weekdays = days;
    terms.standing_window =
      days.length === 0 ? null : (terms.standing_window ?? { start: 390, end: 450 });
  }

  function setWindow(edge: 'start' | 'end', value: string) {
    const minutes = clockToMinutes(value);
    if (minutes === null || !terms.standing_window) return;
    terms.standing_window = { ...terms.standing_window, [edge]: minutes };
  }
</script>

<fieldset class="flex flex-col gap-4">
  <legend class="text-judul-kartu font-bold">Syarat umum</legend>
  <div
    class="grid grid-cols-[minmax(0,1fr)] gap-4 {showsCutoffs
      ? 'tablet:grid-cols-2'
      : 'tablet:grid-cols-3'}"
  >
    <div class="flex flex-col gap-3">
      <Pilihan
        label="Jadwal setor"
        name="settlement_schedule"
        options={optionsOf(SCHEDULE_LABELS)}
        bind:value={
          () => terms.settlement_schedule, (schedule) => (terms = withSchedule(terms, schedule))
        }
      />
      {#if showsCutoffs && terms.settlement_cutoff_minute !== null}
        <Pilihan
          label="Tutup buku setiap hari"
          name="settlement_cutoff_minute"
          options={DAILY_CUTOFFS}
          error={errors.settlement_cutoff}
          bind:value={
            () => String(terms.settlement_cutoff_minute),
            (minute) => (terms.settlement_cutoff_minute = Number(minute))
          }
        />
        <p class="text-kecil text-tinta-redup">
          Cocok untuk toko yang buka 24 jam. Setoran terbit setiap hari untuk penjualan sampai jam
          ini.
        </p>
      {/if}
    </div>
    <Isian
      label="Tempo bayar (hari)"
      name="payment_term_days"
      type="number"
      min="0"
      max="30"
      bind:value={terms.payment_term_days}
      error={errors.payment_term_days}
    />
    <Pilihan
      label="Irama hitung"
      name="count_rhythm"
      options={optionsOf(RHYTHM_LABELS)}
      bind:value={terms.count_rhythm}
    />
    {#if showsCutoffs}
      <Pilihan
        label="Batas pemberitahuan tutup"
        name="notice_cutoff"
        options={CUTOFFS}
        value={cutoff}
        onchange={setCutoff}
      />
    {/if}
  </div>
  <IsianRupiah
    label="Biaya antar gagal per kejadian"
    name="failed_delivery_fee"
    bind:amount={
      () => terms.failed_delivery_fee, (value) => (terms.failed_delivery_fee = value ?? 0)
    }
    error={errors.failed_delivery_fee}
  />
  <div class="flex flex-col gap-2">
    <span class="text-kecil font-semibold">Jadwal antar tetap</span>
    <div class="flex flex-wrap gap-2">
      {#each WEEKDAYS as label, weekday (label)}
        <label
          class="flex min-h-11 items-center gap-2 rounded-kontrol border-[1.5px] border-garis-isian px-3"
        >
          <input
            type="checkbox"
            checked={terms.standing_weekdays.includes(weekday)}
            onchange={() => toggleWeekday(weekday)}
          />
          {label}
        </label>
      {/each}
    </div>
    {#if terms.standing_window}
      <div class="grid grid-cols-2 gap-3">
        <Isian
          label="Antar dari pukul"
          name="standing_start"
          value={minutesToClock(terms.standing_window.start)}
          onchange={(event) => setWindow('start', event.currentTarget.value)}
        />
        <Isian
          label="Sampai pukul"
          name="standing_end"
          value={minutesToClock(terms.standing_window.end)}
          onchange={(event) => setWindow('end', event.currentTarget.value)}
        />
      </div>
    {/if}
    {#if errors.standing_schedule}
      <p class="text-[13px] font-semibold text-cap-merah">{errors.standing_schedule}</p>
    {/if}
  </div>
  <IsianPanjang label="Catatan" name="note" maxlength={500} bind:value={terms.note} />
</fieldset>
