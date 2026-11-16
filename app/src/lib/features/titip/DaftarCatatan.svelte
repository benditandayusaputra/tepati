<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import type { ListEntry } from './records';

  interface Props {
    entries: ListEntry[];
    icon: IconName;
    emptyText: string;
  }

  let { entries, icon, emptyText }: Props = $props();
</script>

{#if entries.length === 0}
  <p class="rounded-kontrol bg-lembar p-4 text-tinta-redup">{emptyText}</p>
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
            <span class="text-kecil text-tinta-redup">{entry.detail}, {formatDate(entry.at)}</span>
          </span>
        </a>
      </li>
    {/each}
  </ul>
{/if}
