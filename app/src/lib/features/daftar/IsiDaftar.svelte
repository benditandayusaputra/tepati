<script lang="ts" generics="T">
  import { page } from '$app/state';
  import { ALL_ROWS, pagingHrefs, type ListResult, type Paging } from '#lib/domain/daftar.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Kerangka from '#lib/ui/Kerangka.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Snippet } from 'svelte';
  import HalamanDaftar from './HalamanDaftar.svelte';
  import { countLabel, failureAction } from './hasil';
  import { LIST_LABELS } from './labels';
  import type { EmptyState, ListView } from './types';

  interface Props {
    result: Promise<ListResult<T[]>> | ListResult<T[]>;
    empty: EmptyState;
    isFiltered: boolean;
    clearHref: string;
    view?: ListView<T>;
    paging?: Paging;
    content?: Snippet<[T[]]>;
  }

  let { result, empty, isFiltered, clearHref, view, paging, content }: Props = $props();

  const SKELETON_ROWS = 5;

  function failureOf(failure: { field: string | null }) {
    const currentHref = page.url.pathname + page.url.search;
    return failureAction(failure, { isFiltered, clearHref, paging, currentHref });
  }
</script>

{#await result}
  <Kerangka shape="baris" lines={SKELETON_ROWS} label={LIST_LABELS.loading} />
{:then list}
  {#if !list.ok}
    {@const action = failureOf(list)}
    <div data-sveltekit-reload>
      <KeadaanKosong icon="masalah-sisa" message={list.message}>
        <Tombol variant="garis" href={action.href}>{action.label}</Tombol>
      </KeadaanKosong>
    </div>
  {:else if list.data.length === 0 && isFiltered}
    <KeadaanKosong icon="saring" message={LIST_LABELS.noMatch}>
      <Tombol variant="garis" href={clearHref}>{LIST_LABELS.showAll}</Tombol>
    </KeadaanKosong>
  {:else if list.data.length === 0}
    <KeadaanKosong message={empty.message} illustration={empty.illustration} icon={empty.icon}>
      <Tombol href={empty.action.href}>{empty.action.label}</Tombol>
    </KeadaanKosong>
  {:else if content}
    {@render content(list.data)}
  {:else if view}
    <div
      class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-md shadow-tinta/10 laptop:p-5"
    >
      <p role="status" class="text-kecil text-tinta-redup">
        {countLabel(list.data.length, view.noun, paging !== undefined)}
      </p>
      <Tabel
        caption={view.caption}
        columns={view.columns}
        rows={list.data.map(view.rowOf)}
        isSortable={paging === undefined}
        thumbnailIcon={view.thumbnailIcon}
        pageSize={paging ? ALL_ROWS : undefined}
      />
      {#if paging}
        <HalamanDaftar label={view.caption} hrefs={pagingHrefs(paging, list.nextCursor)} />
      {/if}
    </div>
  {/if}
{/await}
