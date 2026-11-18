<script lang="ts">
  import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
  import { toneClassOf } from './cell-tone';

  interface Props {
    caption: string;
    columns: TableColumn[];
    rows: TableRow[];
  }

  let { caption, columns, rows }: Props = $props();
  let titleKey = $derived(columns[0]?.key ?? '');
  let details = $derived(columns.slice(1));
</script>

<ul aria-label={caption} class="flex flex-col gap-2">
  {#each rows as row (row.key)}
    <li class="relative rounded-kontrol border border-garis-tipis p-3.5">
      <p class="text-isi font-bold">
        {#if row.href}
          <a href={row.href} class="font-bold underline after:absolute after:inset-0"
            >{row.cells[titleKey] ?? ''}</a
          >
        {:else}
          {row.cells[titleKey] ?? ''}
        {/if}
      </p>
      <dl class="mt-1 grid grid-cols-[minmax(0,1fr)_auto] gap-x-3 gap-y-1 text-kecil">
        {#each details as column (column.key)}
          <dt class="text-tinta-redup">{column.label}</dt>
          <dd
            class="text-right font-semibold {column.isNumeric ? 'angka' : ''} {toneClassOf(
              row,
              column.key,
            )}"
          >
            {row.cells[column.key] ?? ''}
          </dd>
        {/each}
      </dl>
    </li>
  {/each}
</ul>
