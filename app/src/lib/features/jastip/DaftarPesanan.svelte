<script lang="ts">
  import { filterRows, pageOf } from '#lib/domain/tabel.ts';
  import { LIST_LABELS } from '#lib/features/daftar/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import TabelHalaman from '#lib/ui/TabelHalaman.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Snippet } from 'svelte';
  import KartuPesanan from './KartuPesanan.svelte';
  import { ORDER_GROUP_LABEL } from './labels';
  import { groupCounts, ORDER_GROUPS, toTableRow, type OrderRow } from './pesanan';

  interface Props {
    caption: string;
    rows: OrderRow[];
    searchLabel: string;
    sessions?: { value: string; label: string }[];
    emptyMessage: string;
    empty?: Snippet;
  }

  let { caption, rows, searchLabel, sessions, emptyMessage, empty }: Props = $props();

  const ORDER_PAGE_SIZE = 10;
  const GROUP_EMPTY = 'Belum ada pesanan di kelompok ini.';
  const id = $props.id();
  let query = $state('');
  let sessionID = $state('');
  let group = $state<string>('berjalan');
  let page = $state(1);
  let scoped = $derived(sessionID ? rows.filter((row) => row.sessionID === sessionID) : rows);
  let matched = $derived.by(() => {
    const keys = new Set(filterRows(scoped.map(toTableRow), query).map((row) => row.key));
    return scoped.filter((row) => keys.has(row.id));
  });
  let counts = $derived(groupCounts(matched));
  let tabs = $derived(
    ORDER_GROUPS.map((key) => ({ key, label: `${ORDER_GROUP_LABEL[key]} (${counts[key]})` })),
  );
  let isFiltered = $derived(query.trim() !== '' || sessionID !== '');
  let sessionOptions = $derived([{ value: '', label: 'Semua sesi' }, ...(sessions ?? [])]);

  function inGroup(key: string): OrderRow[] {
    return matched.filter((row) => row.group === key);
  }

  function reset() {
    query = '';
    sessionID = '';
    page = 1;
  }
</script>

{#if rows.length === 0}
  {#if empty}{@render empty()}{:else}<KeadaanKosong message={emptyMessage} />{/if}
{:else}
  <div class="flex flex-col gap-4">
    <div
      class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]"
    >
      <Isian
        type="search"
        name="cari-{id}"
        label={searchLabel}
        bind:value={() => query, (next: string) => ((query = next), (page = 1))}
      />
      {#if sessions}
        <Pilihan label="Sesi" name="sesi-{id}" options={sessionOptions} bind:value={sessionID} />
      {/if}
    </div>
    <p role="status" class="sr-only">{matched.length} pesanan cocok</p>
    <TabPilihan
      label="Filter status"
      {tabs}
      bind:selected={() => group, (next: string) => ((group = next), (page = 1))}
    >
      {#snippet panel(key)}
        {@const current = pageOf(inGroup(key), page, ORDER_PAGE_SIZE)}
        {#if current.rows.length === 0}
          <KeadaanKosong message={isFiltered ? LIST_LABELS.noMatch : GROUP_EMPTY}>
            {#if isFiltered}
              <Tombol variant="garis" onclick={reset}>{LIST_LABELS.showAll}</Tombol>
            {/if}
          </KeadaanKosong>
        {:else}
          <ul aria-label={caption} class="grid grid-cols-[minmax(0,1fr)] gap-3 desktop:grid-cols-2">
            {#each current.rows as row (row.id)}<KartuPesanan {row} />{/each}
          </ul>
          {#if current.pageCount > 1}
            <TabelHalaman
              label={caption}
              page={current.page}
              pageCount={current.pageCount}
              onChange={(next) => (page = next)}
            />
          {/if}
        {/if}
      {/snippet}
    </TabPilihan>
  </div>
{/if}
