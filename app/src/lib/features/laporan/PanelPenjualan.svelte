<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import PilihanSegmen from '#lib/features/dasbor/PilihanSegmen.svelte';
  import GrafikBatang from '#lib/ui/GrafikBatang.svelte';
  import GrafikDonat from '#lib/ui/GrafikDonat.svelte';
  import GrafikKolom from '#lib/ui/GrafikKolom.svelte';
  import GrafikTumpuk from '#lib/ui/GrafikTumpuk.svelte';
  import { reportFileName } from './blok';
  import { COLUMNS, LABELS, SIDE_LABELS } from './labels';
  import PanelLaporan from './PanelLaporan.svelte';
  import {
    groupOptions,
    partnerShareBars,
    returnPoints,
    salesPoints,
    salesSheet,
    shareSlices,
    type SalesGroup,
  } from './penjualan';
  import type { SalesReport } from './types';

  interface Props {
    report: SalesReport;
    businessName: string;
  }

  let { report, businessName }: Props = $props();

  let group = $state<SalesGroup>('mitra');
  let sheet = $derived(salesSheet(report, group, businessName));
  let points = $derived(salesPoints(report));
  let slices = $derived(shareSlices(report));
  let returns = $derived(returnPoints(report));
</script>

<PanelLaporan report={sheet} fileName={reportFileName('penjualan', report.period)}>
  {#snippet chart()}
    <div class="grid grid-cols-[minmax(0,1fr)] gap-5 desktop:grid-cols-2">
      <div class="desktop:col-span-2">
        <GrafikKolom
          title="Omzet harian"
          {points}
          formatValue={formatRupiah}
          labelHeader={COLUMNS.date}
          valueHeader={COLUMNS.gross}
          emptyMessage={LABELS.dailyChartEmpty}
          headingLevel={3}
        />
      </div>
      <GrafikDonat
        title="Pembagian omzet"
        {slices}
        totalLabel={COLUMNS.gross}
        totalValue={formatRupiah(report.totals.gross_amount)}
        labelHeader="Bagian"
        valueHeader="Jumlah"
        emptyMessage={LABELS.shareChartEmpty}
        headingLevel={3}
      />
      <GrafikBatang
        title="Produk paling banyak dikembalikan"
        points={returns}
        labelHeader={LABELS.product}
        valueHeader={COLUMNS.returned}
        emptyMessage={LABELS.returnChartEmpty}
        headingLevel={3}
      />
      <div class="desktop:col-span-2">
        <GrafikTumpuk
          title={LABELS.partnerShareTitle}
          bars={partnerShareBars(report)}
          labelHeader={SIDE_LABELS[report.side].partner}
          valueHeader={COLUMNS.gross}
          emptyMessage={LABELS.partnerShareEmpty}
          headingLevel={3}
        />
      </div>
    </div>
  {/snippet}
  {#snippet controls()}
    <PilihanSegmen
      label={LABELS.groupBy}
      options={groupOptions(report.side)}
      bind:selected={group}
    />
  {/snippet}
</PanelLaporan>
