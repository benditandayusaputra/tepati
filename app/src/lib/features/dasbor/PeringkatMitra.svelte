<script lang="ts">
  import type { TableSort } from '#lib/domain/tabel.ts';
  import Tabel from '#lib/ui/Tabel.svelte';
  import { LABELS } from './labels';
  import type { Side, TopPartner } from './types';
  import { partnerColumns, partnerRows, SIDE_COPY } from './usaha';

  interface Props {
    side: Side;
    partners: TopPartner[];
  }

  let { side, partners }: Props = $props();

  const TOP_PAGE_SIZE = 5;
  const INITIAL_SORT: TableSort = { key: 'omzet', direction: 'descending' };
  const id = $props.id();
  let title = $derived(SIDE_COPY[side].partnersTitle);
</script>

<section
  aria-labelledby="{id}-judul"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5 desktop:col-span-2"
>
  <h2 id="{id}-judul" class="text-judul-kartu font-bold">{title}</h2>
  <Tabel
    caption={title}
    columns={partnerColumns(side)}
    rows={partnerRows(partners)}
    pageSize={TOP_PAGE_SIZE}
    initialSort={INITIAL_SORT}
    emptyMessage={LABELS.emptyPartners}
  />
</section>
