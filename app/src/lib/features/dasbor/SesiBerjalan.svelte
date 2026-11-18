<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import KemajuanSesi from '#lib/features/jastip/KemajuanSesi.svelte';
  import { SESSION_STATUS } from '#lib/features/jastip/labels.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { deadlineLabel, LABELS } from './labels';
  import type { SessionProgress } from './types';

  interface Props {
    sessions: SessionProgress[];
    timezone: string;
  }

  let { sessions, timezone }: Props = $props();

  const id = $props.id();
</script>

<section
  aria-labelledby="{id}-judul"
  class="flex h-full flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
>
  <h2 id="{id}-judul" class="text-judul-kartu font-bold">{LABELS.runningSessions}</h2>
  {#if sessions.length === 0}
    <KeadaanKosong illustration="IL-09" message={LABELS.emptySessions}>
      <Tombol href="/app/jastip/sesi/baru">{LABELS.newSession}</Tombol>
    </KeadaanKosong>
  {:else}
    <ul class="flex flex-col divide-y divide-garis-tipis">
      {#each sessions as session (session.id)}
        <li class="flex flex-col gap-2 py-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <a
              href="/app/jastip/sesi/{session.id}"
              class="inline-flex min-h-11 items-center font-bold no-underline">{session.title}</a
            >
            <Chip label={SESSION_STATUS[session.status] ?? session.status} />
          </div>
          <p class="text-kecil text-tinta-redup">
            {deadlineLabel(formatDateTimeInZone(session.order_deadline, timezone))}
          </p>
          <KemajuanSesi {session} />
        </li>
      {/each}
    </ul>
  {/if}
</section>
