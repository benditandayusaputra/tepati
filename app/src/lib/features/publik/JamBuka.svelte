<script lang="ts">
  import { minutesToClock } from '#lib/domain/zones.ts';
  import { WEEKDAYS } from '#lib/features/usaha/types.ts';
  import type { DayHours } from './types';

  let { hours }: { hours: DayHours[] } = $props();

  function rangesOf(day: DayHours): string {
    if (day.open.length === 0) return 'Tutup';
    return day.open
      .map((range) => `${minutesToClock(range.start)} sampai ${minutesToClock(range.end)}`)
      .join(', ');
  }
</script>

<dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-6 gap-y-1 text-kecil">
  {#each hours as day (day.weekday)}
    <dt class="font-semibold">{WEEKDAYS[day.weekday]}</dt>
    <dd class="angka">{rangesOf(day)}</dd>
  {/each}
</dl>
