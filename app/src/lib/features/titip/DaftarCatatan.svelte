<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import type { EmptyState } from '#lib/features/daftar/types.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { ListEntry } from './records';

  interface Props {
    entries: ListEntry[];
    timezone: string;
    empty: EmptyState;
  }

  let { entries, timezone, empty }: Props = $props();
  let icon = $derived(empty.icon ?? 'kotak');
</script>

{#if entries.length === 0}
  <KeadaanKosong {icon} message={empty.message}>
    <Tombol href={empty.action.href}>{empty.action.label}</Tombol>
  </KeadaanKosong>
{:else}
  <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each entries as entry (entry.id)}
      <li>
        <a
          href={entry.href}
          class="flex min-h-11 items-center gap-4 rounded-kartu bg-lembar p-4 no-underline shadow-lembar hover:outline-2"
        >
          <IkonTile name={icon} />
          <span class="flex min-w-0 flex-col">
            <span class="font-bold">{entry.title}</span>
            <span class="font-mono text-kecil">{entry.number}</span>
            <span class="text-kecil text-tinta-redup"
              >{entry.detail}, {formatDateTimeInZone(entry.at, timezone)}</span
            >
          </span>
        </a>
      </li>
    {/each}
  </ul>
{/if}
