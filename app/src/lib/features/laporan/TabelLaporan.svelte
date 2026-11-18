<script lang="ts">
  import { tableOf, type BlockSpan, type ReportBlock } from '#lib/domain/laporan.ts';
  import Tabel from '#lib/ui/Tabel.svelte';

  interface Props {
    block: ReportBlock;
  }

  let { block }: Props = $props();

  const id = $props.id();
  const REPORT_PAGE_SIZE = 20;
  const SPAN: Record<BlockSpan, string> = { full: 'desktop:col-span-2', half: '' };

  let table = $derived(tableOf(block));
</script>

<section
  aria-labelledby="{id}-judul"
  class="flex min-w-0 flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-lembar laptop:p-5 {SPAN[
    block.span
  ]}"
>
  <h3 id="{id}-judul" class="text-judul-kartu font-bold">{block.title}</h3>
  {#if block.note}
    <p class="text-kecil text-tinta-redup">{block.note}</p>
  {/if}
  <Tabel
    caption={block.title}
    columns={table.columns}
    rows={table.rows}
    pageSize={REPORT_PAGE_SIZE}
    isSearchable={block.rows.length > REPORT_PAGE_SIZE}
    emptyMessage={block.emptyMessage}
  />
</section>
