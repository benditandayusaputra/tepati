<script lang="ts">
  import { countdown } from '#lib/domain/countdown.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import type { Task } from '#lib/features/titip/records.ts';
  import KartuTugas from '#lib/ui/KartuTugas.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';

  interface Props {
    tasks: Task[];
    serverTime: string;
    limit?: number;
  }

  let { tasks, serverTime, limit }: Props = $props();

  const SLOW_TICK_MS = 30_000;
  const FAST_TICK_MS = 1_000;
  const GROUP_ORDER = ['Perlu persetujuan Anda', 'Uang', 'Antar dan jadwal', 'Menunggu pihak lain'];
  const ICONS: Record<string, IconName> = {
    'Perlu persetujuan Anda': 'catat',
    Uang: 'dompet',
    'Antar dan jadwal': 'antar',
    'Menunggu pihak lain': 'jam',
  };

  let offset = $derived(new Date(serverTime).getTime() - Date.now());
  let now = $state(Date.now());
  let shown = $derived(limit ? tasks.slice(0, limit) : tasks);
  let hasLive = $derived(
    shown.some((task) => countdown(task.consequence, task.due_at, now + offset).isLive),
  );
  let groups = $derived(
    GROUP_ORDER.map((group) => ({
      group,
      items: shown.filter((task) => task.group === group),
    })).filter((entry) => entry.items.length > 0),
  );

  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), hasLive ? FAST_TICK_MS : SLOW_TICK_MS);
    return () => clearInterval(timer);
  });
</script>

{#if shown.length === 0}
  <p class="rounded-kontrol bg-lembar p-4 text-tinta-redup">
    Tidak ada tugas. Semua catatan sudah beres.
  </p>
{:else}
  <div class="flex flex-col gap-5">
    {#each groups as entry (entry.group)}
      <section aria-label={entry.group} class="flex flex-col gap-2">
        <h3 class="text-kecil font-bold text-tinta-redup">{entry.group}</h3>
        {#each entry.items as task (task.link + task.kind)}
          {@const timer = countdown(task.consequence, task.due_at, now + offset)}
          <KartuTugas
            icon={ICONS[task.group] ?? 'catat'}
            title={task.title}
            detail={task.amount > 0
              ? `${task.partner_name}, ${formatRupiah(task.amount)}`
              : task.partner_name}
            countdown={timer.text}
            isUrgent={timer.isUrgent}
            actionLabel={task.is_waiting ? 'Lihat' : 'Buka'}
            actionHref={task.link}
            isSecondaryAction={task.is_waiting}
          />
        {/each}
      </section>
    {/each}
  </div>
{/if}
