<script lang="ts">
  import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
  import { toneClassOf } from './cell-tone';
  import FotoMini from './FotoMini.svelte';
  import type { IconName } from './ikon';

  interface Props {
    caption: string;
    columns: TableColumn[];
    rows: TableRow[];
    thumbnailIcon: IconName;
  }

  let { caption, columns, rows, thumbnailIcon }: Props = $props();
  let titleKey = $derived(columns[0]?.key ?? '');
  let details = $derived(columns.slice(1));
</script>

<ul aria-label={caption} class="flex flex-col gap-2">
  {#each rows as row (row.key)}
    <li class="relative rounded-kontrol border border-garis-tipis bg-lembar p-3.5 shadow-lembar">
      <div class="flex items-center gap-3">
        {#if row.imageFileID !== undefined}
          <FotoMini fileID={row.imageFileID} icon={thumbnailIcon} />
        {/if}
        <p class="min-w-0 text-isi font-bold">
          {#if row.href}
            <a href={row.href} class="font-bold underline after:absolute after:inset-0"
              >{row.cells[titleKey] ?? ''}</a
            >
          {:else}
            {row.cells[titleKey] ?? ''}
          {/if}
        </p>
      </div>
      <dl class="mt-1 grid grid-cols-[fit-content(50%)_minmax(0,1fr)] gap-x-3 gap-y-1 text-kecil">
        {#each details as column (column.key)}
          <dt class="text-tinta-redup">{column.label}</dt>
          <dd
            class="text-right font-semibold wrap-anywhere {column.isNumeric
              ? 'angka'
              : ''} {toneClassOf(row, column.key)}"
          >
            {row.cells[column.key] ?? ''}
          </dd>
        {/each}
      </dl>
    </li>
  {/each}
</ul>
