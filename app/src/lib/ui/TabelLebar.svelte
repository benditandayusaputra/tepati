<script lang="ts">
  import type { SortDirection, TableColumn, TableRow, TableSort } from '#lib/domain/tabel.ts';
  import { toneClassOf } from './cell-tone';
  import FotoMini from './FotoMini.svelte';
  import Ikon from './Ikon.svelte';
  import type { IconName } from './ikon';

  interface Props {
    caption: string;
    columns: TableColumn[];
    rows: TableRow[];
    sort: TableSort | null;
    onSort: (key: string) => void;
    isSortable: boolean;
    thumbnailIcon: IconName;
  }

  let { caption, columns, rows, sort, onSort, isSortable, thumbnailIcon }: Props = $props();

  const SORT_ICON_TURN: Record<SortDirection, string> = {
    ascending: '-rotate-90',
    descending: 'rotate-90',
  };
  const SORT_ICON_SIZE = 16;
  const SORT_HINT_SIZE = 12;
</script>

<div class="-mx-1.5 overflow-x-auto px-1.5 pt-0.5">
  <table class="w-full text-kecil">
    <caption class="sr-only">{caption}</caption>
    <thead>
      <tr>
        {#each columns as column (column.key)}
          <th
            scope="col"
            aria-sort={isSortable && sort?.key === column.key ? sort.direction : undefined}
            class="py-1 pr-6 font-semibold text-tinta-redup last:pr-0 {column.isNumeric
              ? 'text-right'
              : 'text-left'}"
          >
            {#if isSortable}
              <button
                type="button"
                class="inline-flex min-h-11 min-w-11 items-center gap-1 font-semibold {column.isNumeric
                  ? 'justify-end'
                  : ''}"
                onclick={() => onSort(column.key)}
              >
                {#if sort?.key === column.key}
                  <span class="inline-flex {SORT_ICON_TURN[sort.direction]}">
                    <Ikon name="panah-kanan" size={SORT_ICON_SIZE} />
                  </span>
                {:else}
                  <span class="inline-flex flex-col opacity-50">
                    <span class="-mb-1 inline-flex {SORT_ICON_TURN.ascending}">
                      <Ikon name="panah-kanan" size={SORT_HINT_SIZE} />
                    </span>
                    <span class="inline-flex {SORT_ICON_TURN.descending}">
                      <Ikon name="panah-kanan" size={SORT_HINT_SIZE} />
                    </span>
                  </span>
                {/if}
                {column.label}
              </button>
            {:else}
              {column.label}
            {/if}
          </th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each rows as row (row.key)}
        <tr>
          {#each columns as column, index (column.key)}
            <td
              class="border-t border-garis-tipis py-2.5 pr-6 last:pr-0 {column.isNumeric
                ? 'text-right whitespace-nowrap angka'
                : ''} {toneClassOf(row, column.key)}"
            >
              {#if index === 0}
                <div class="flex items-center gap-3">
                  {#if row.imageFileID !== undefined}
                    <FotoMini fileID={row.imageFileID} icon={thumbnailIcon} />
                  {/if}
                  {#if row.href}
                    <a
                      href={row.href}
                      class="inline-flex min-h-11 items-center font-semibold whitespace-nowrap underline"
                      >{row.cells[column.key] ?? ''}</a
                    >
                  {:else}
                    {row.cells[column.key] ?? ''}
                  {/if}
                </div>
              {:else}
                {row.cells[column.key] ?? ''}
              {/if}
            </td>
          {/each}
        </tr>
      {/each}
    </tbody>
  </table>
</div>
