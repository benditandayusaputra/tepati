<script lang="ts">
  import { percentOf } from '#lib/domain/grafik.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { SESSION_STATUS } from '#lib/features/jastip/labels.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { deadlineLabel, LABELS, progressLabel } from './labels';
  import type { SessionProgress } from './types';

  interface Props {
    sessions: SessionProgress[];
    timezone: string;
  }

  let { sessions, timezone }: Props = $props();

  const id = $props.id();
</script>

{#snippet bar(percent: number)}
  <div class="h-2 rounded-cap bg-karbon-lembut" aria-hidden="true">
    <div class="h-2 rounded-cap bg-karbon" style:width="{percent}%"></div>
  </div>
{/snippet}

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
            <span class="rounded-cap bg-karbon-lembut px-2 text-[13px] font-semibold text-karbon">
              {SESSION_STATUS[session.status] ?? session.status}
            </span>
          </div>
          <p class="text-kecil text-tinta-redup">
            {deadlineLabel(formatDateTimeInZone(session.order_deadline, timezone))}
          </p>
          <p class="text-kecil angka">
            {progressLabel(session.orders, session.order_quota, LABELS.orderNoun)}
          </p>
          {@render bar(percentOf(session.orders, session.order_quota))}
          <p class="text-kecil angka">
            {progressLabel(session.units_bought, session.units_ordered, LABELS.boughtNoun)}
          </p>
          {@render bar(percentOf(session.units_bought, session.units_ordered))}
        </li>
      {/each}
    </ul>
  {/if}
</section>
