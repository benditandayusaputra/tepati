<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { EVENT_LABELS } from './labels';
  import type { DropEvent } from './records';

  interface Props {
    events: DropEvent[];
    timezone: string;
  }

  let { events, timezone }: Props = $props();
</script>

<section aria-labelledby="log-perjalanan" class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="log-perjalanan" class="text-judul-kartu font-bold">Log perjalanan barang</h2>
  <ol class="mt-3 flex flex-col gap-3 border-l-2 border-garis-tipis pl-4">
    {#each events as event, index (index)}
      <li>
        <p class="font-semibold">{EVENT_LABELS[event.kind] ?? event.kind}</p>
        <p class="text-kecil text-tinta-redup">
          {formatDateTimeInZone(event.at, timezone)}, segel
          <span class="font-mono">{event.seal_code}</span>
        </p>
      </li>
    {/each}
  </ol>
</section>
