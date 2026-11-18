<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import type { JastipSession } from '#lib/features/jastip/types.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import { deadlineLabel, LABELS } from './labels';

  interface Props {
    sessions: JastipSession[];
  }

  let { sessions }: Props = $props();

  const SESSIONS_SHOWN = 3;
  const id = $props.id();
  let shown = $derived(sessions.slice(0, SESSIONS_SHOWN));
</script>

<section
  aria-labelledby="{id}-judul"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5 desktop:col-span-2"
>
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h2 id="{id}-judul" class="text-judul-kartu font-bold">{LABELS.openSessions}</h2>
    <a href="/cari/jastip" class="inline-flex min-h-11 items-center text-kecil">
      {LABELS.seeAll}<span class="sr-only">&nbsp;{LABELS.allSessions}</span>
    </a>
  </div>
  {#if shown.length === 0}
    <KeadaanKosong illustration="IL-09" message={LABELS.emptyOpenSessions} />
  {:else}
    <ul class="grid grid-cols-[repeat(auto-fit,minmax(min(16rem,100%),1fr))] gap-3">
      {#each shown as session (session.id)}
        <li>
          <a
            href="/jastip/{session.code}"
            class="flex h-full min-h-11 flex-col gap-1 rounded-kontrol border border-garis-tipis p-3.5 no-underline"
          >
            <span class="font-bold">{session.title}</span>
            <span class="text-kecil">{session.jastiper_name}</span>
            <span class="text-kecil text-tinta-redup">
              {deadlineLabel(formatDateTimeInZone(session.order_deadline, session.timezone))}
            </span>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</section>
