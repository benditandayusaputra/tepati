<script lang="ts">
  import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
  import type { Snippet } from 'svelte';
  import Ikon from './Ikon.svelte';
  import IkonTile from './IkonTile.svelte';
  import type { IconName } from './ikon';
  import KeadaanKosong from './KeadaanKosong.svelte';
  import Tabel from './Tabel.svelte';
  import Tombol from './Tombol.svelte';

  interface Props {
    title: string;
    headingLevel?: 2 | 3;
    icon?: IconName;
    columns: TableColumn[];
    rows: TableRow[];
    isEmpty: boolean;
    emptyMessage: string;
    controls?: Snippet;
    children: Snippet;
  }

  let {
    title,
    headingLevel = 2,
    icon = 'grafik',
    columns,
    rows,
    isEmpty,
    emptyMessage,
    controls,
    children,
  }: Props = $props();

  const LABELS = { asTable: 'Lihat sebagai tabel', asChart: 'Lihat sebagai grafik' };
  const TOGGLE_ICON_SIZE = 18;
  const id = $props.id();
  const headingID = `${id}-judul`;
  let isTable = $state(false);
</script>

<section
  aria-labelledby={headingID}
  class="flex h-full min-w-0 flex-col gap-4 rounded-kartu bg-lembar p-4 shadow-md shadow-tinta/10 laptop:p-5"
>
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div class="flex min-w-0 items-center gap-3">
      <IkonTile name={icon} />
      <svelte:element this={`h${headingLevel}`} id={headingID} class="text-judul-kartu font-bold">
        {title}
      </svelte:element>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      {@render controls?.()}
      {#if !isEmpty}
        <Tombol variant="garis" onclick={() => (isTable = !isTable)}>
          <Ikon name={isTable ? 'grafik' : 'laporan'} size={TOGGLE_ICON_SIZE} />
          {isTable ? LABELS.asChart : LABELS.asTable}
        </Tombol>
      {/if}
    </div>
  </div>
  {#if isEmpty}
    <KeadaanKosong icon="grafik" message={emptyMessage} />
  {:else if isTable}
    <Tabel caption={title} {columns} {rows} />
  {:else}
    <div class="flex flex-1 flex-col">{@render children()}</div>
  {/if}
</section>
