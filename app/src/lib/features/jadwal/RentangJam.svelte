<script lang="ts">
  import { minutesToClock } from '#lib/domain/zones.ts';
  import type { TimeRange } from './types';

  interface Props {
    caption: string;
    name: string;
    range: TimeRange | undefined;
    startLabel: string;
    endLabel: string;
  }

  let { caption, name, range, startLabel, endLabel }: Props = $props();
  const INPUT =
    'min-h-11 min-w-0 flex-1 rounded-kontrol border-[1.5px] border-garis-isian bg-lembar px-2 angka';

  const clockOf = (minute: number | undefined) =>
    minute === undefined ? '' : minutesToClock(minute).replace('.', ':');
</script>

<div class="flex min-w-0 flex-col gap-1.5">
  <span class="text-kecil font-semibold">{caption}</span>
  <div class="flex items-center gap-2">
    <input
      type="time"
      name="{name}_start"
      value={clockOf(range?.start)}
      aria-label={startLabel}
      class={INPUT}
    />
    <span aria-hidden="true" class="text-kecil text-tinta-redup">sampai</span>
    <input
      type="time"
      name="{name}_end"
      value={clockOf(range?.end)}
      aria-label={endLabel}
      class={INPUT}
    />
  </div>
</div>
