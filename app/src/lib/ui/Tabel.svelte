<script lang="ts">
  import {
    filterRows,
    nextSort,
    pageOf,
    sortRows,
    type TableColumn,
    type TableRow,
    type TableSort,
  } from '#lib/domain/tabel.ts';
  import { untrack } from 'svelte';
  import type { IconName } from './ikon';
  import Isian from './Isian.svelte';
  import KeadaanKosong from './KeadaanKosong.svelte';
  import TabelHalaman from './TabelHalaman.svelte';
  import TabelKartu from './TabelKartu.svelte';
  import TabelLebar from './TabelLebar.svelte';

  const DEFAULT_PAGE_SIZE = 10;
  const NARROW_COLUMNS = 3;
  const NO_MATCH = 'Tidak ada yang cocok dengan pencarian.';

  interface Props {
    caption: string;
    columns: TableColumn[];
    rows: TableRow[];
    pageSize?: number;
    isSearchable?: boolean;
    searchLabel?: string;
    emptyMessage?: string;
    initialSort?: TableSort | null;
    isSortable?: boolean;
    thumbnailIcon?: IconName;
  }

  let {
    caption,
    columns,
    rows,
    pageSize = DEFAULT_PAGE_SIZE,
    isSearchable = false,
    searchLabel = 'Cari di tabel',
    emptyMessage = 'Belum ada data.',
    initialSort = null,
    isSortable = true,
    thumbnailIcon = 'kotak',
  }: Props = $props();

  const id = $props.id();
  let query = $state('');
  let sort = $state(untrack(() => initialSort));
  let page = $state(1);
  let filtered = $derived(filterRows(rows, query));
  let current = $derived(pageOf(sortRows(filtered, sort), page, pageSize));
  let isNarrow = $derived(columns.length <= NARROW_COLUMNS);

  function search(next: string) {
    query = next;
    page = 1;
  }

  function changeSort(key: string) {
    sort = nextSort(sort, key);
    page = 1;
  }
</script>

<div class="flex min-w-0 flex-col gap-3">
  {#if isSearchable}
    <Isian
      type="search"
      name="cari-{id}"
      label={searchLabel}
      bind:value={() => query, (next: string) => search(next)}
    />
    <p role="status" class="sr-only">{filtered.length} baris cocok</p>
  {/if}
  {#if filtered.length === 0}
    <KeadaanKosong message={query.trim() ? NO_MATCH : emptyMessage} />
  {:else if isNarrow}
    <TabelLebar
      {caption}
      {columns}
      rows={current.rows}
      {sort}
      onSort={changeSort}
      {isSortable}
      {thumbnailIcon}
    />
  {:else}
    <div class="hidden tablet:block">
      <TabelLebar
        {caption}
        {columns}
        rows={current.rows}
        {sort}
        onSort={changeSort}
        {isSortable}
        {thumbnailIcon}
      />
    </div>
    <div class="tablet:hidden">
      <TabelKartu {caption} {columns} rows={current.rows} {thumbnailIcon} />
    </div>
  {/if}
  {#if current.pageCount > 1}
    <TabelHalaman
      label={caption}
      page={current.page}
      pageCount={current.pageCount}
      onChange={(next) => (page = next)}
    />
  {/if}
</div>
