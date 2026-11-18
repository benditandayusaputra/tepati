<script lang="ts">
  import type { TaskInbox } from '#lib/features/titip/records.ts';
  import KotakTugas from '#lib/features/tugas/KotakTugas.svelte';
  import { LABELS } from './labels';

  interface Props {
    inbox: TaskInbox;
  }

  let { inbox }: Props = $props();

  const TASKS_SHOWN = 5;
</script>

<section aria-labelledby="kotak-tugas">
  <div class="mb-3 flex items-center justify-between gap-3">
    <h2 id="kotak-tugas" class="text-judul-kartu font-bold">
      {LABELS.tasks}
      {#if inbox.open_count > 0}<span class="angka">({inbox.open_count})</span>{/if}
    </h2>
    <a href="/app/tugas" class="inline-flex min-h-11 items-center text-kecil">
      {LABELS.seeAll}<span class="sr-only">&nbsp;{LABELS.allTasks}</span>
    </a>
  </div>
  <KotakTugas tasks={inbox.tasks} serverTime={inbox.server_time} limit={TASKS_SHOWN} />
</section>
