<script lang="ts">
  import { page } from '$app/state';
  import { formatThousands } from '#lib/domain/rupiah.ts';
  import { reportFileName } from '#lib/features/laporan/blok.ts';
  import { dailySheet } from '#lib/features/laporan/harian.ts';
  import { jastipSheet } from '#lib/features/laporan/jastip.ts';
  import { LABELS } from '#lib/features/laporan/labels.ts';
  import PanelLaporan from '#lib/features/laporan/PanelLaporan.svelte';
  import PanelPembukuan from '#lib/features/laporan/PanelPembukuan.svelte';
  import PanelPenjualan from '#lib/features/laporan/PanelPenjualan.svelte';
  import { spendingSheet } from '#lib/features/laporan/pengeluaran.ts';
  import PilihTanggal from '#lib/features/laporan/PilihTanggal.svelte';
  import RentangLaporan from '#lib/features/laporan/RentangLaporan.svelte';
  import { disputeSheet, progressSlices } from '#lib/features/laporan/sanggahan.ts';
  import { paymentBars, settlementSheet } from '#lib/features/laporan/setoran.ts';
  import { PAGE_TITLES, sideOf, TAB_LABELS } from '#lib/features/laporan/tabs.ts';
  import TungguLaporan from '#lib/features/laporan/TungguLaporan.svelte';
  import type { RangeState, TabKey } from '#lib/features/laporan/types.ts';
  import GrafikDonat from '#lib/ui/GrafikDonat.svelte';
  import GrafikTumpuk from '#lib/ui/GrafikTumpuk.svelte';
  import Kerangka from '#lib/ui/Kerangka.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import { untrack } from 'svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  let selected = $state(untrack(() => data.tab));
  let tabs = $derived(data.tabs.map((key) => ({ key, label: TAB_LABELS[key] })));
  let businessName = $derived(data.organization?.name ?? data.user.fullName);
  let pageTitle = $derived(PAGE_TITLES[data.role]);
</script>

<svelte:head>
  <title>{pageTitle}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold print:hidden">{pageTitle}</h1>

<div class="mt-5">
  {#if tabs.length > 1}
    <TabPilihan label={LABELS.tablist} {tabs} bind:selected {panel} />
  {:else}
    {@render panel(tabs[0]?.key ?? '')}
  {/if}
</div>

{#snippet range(key: TabKey, state: RangeState)}
  <RentangLaporan tab={key} {state} />
{/snippet}

{#snippet panel(key: string)}
  <div class="flex flex-col gap-5">
    {#if key === 'penjualan'}
      <TungguLaporan report={data.penjualan}>
        {#snippet controls(state)}{@render range('penjualan', state)}{/snippet}
        {#snippet children(report)}<PanelPenjualan {report} {businessName} />{/snippet}
      </TungguLaporan>
    {:else if key === 'harian'}
      <TungguLaporan report={data.harian}>
        {#snippet controls()}
          <PilihTanggal value={page.url.searchParams.get('tanggal') ?? ''} />
        {/snippet}
        {#snippet children(report)}
          <PanelLaporan
            report={dailySheet(report, businessName)}
            fileName="laporan-rekap-harian-{report.period.from}.xlsx"
          />
        {/snippet}
      </TungguLaporan>
    {:else if key === 'setoran'}
      <TungguLaporan report={data.setoran}>
        {#snippet controls(state)}{@render range('setoran', state)}{/snippet}
        {#snippet children(report)}
          <PanelLaporan
            report={settlementSheet(report, sideOf(data.role), businessName)}
            fileName={reportFileName('setoran', report.period)}
          >
            {#snippet aside()}
              <GrafikTumpuk
                title={LABELS.paymentTitle}
                bars={paymentBars(report)}
                labelHeader="Status"
                valueHeader="Tagihan"
                emptyMessage={LABELS.paymentEmpty}
                headingLevel={3}
              />
            {/snippet}
          </PanelLaporan>
        {/snippet}
      </TungguLaporan>
    {:else if key === 'sanggahan'}
      <TungguLaporan report={data.sanggahan}>
        {#snippet controls(state)}{@render range('sanggahan', state)}{/snippet}
        {#snippet children(report)}
          <PanelLaporan
            report={disputeSheet(report, businessName)}
            fileName={reportFileName('sanggahan', report.period)}
          >
            {#snippet aside()}
              <GrafikDonat
                title="Selesai dan berjalan"
                slices={progressSlices(report)}
                totalLabel="Dibuka"
                totalValue={formatThousands(report.opened)}
                labelHeader="Keadaan"
                valueHeader="Sanggahan"
                emptyMessage={LABELS.disputeChartEmpty}
                headingLevel={3}
              />
            {/snippet}
          </PanelLaporan>
        {/snippet}
      </TungguLaporan>
    {:else if key === 'jastip'}
      <TungguLaporan report={data.jastip}>
        {#snippet controls(state)}{@render range('jastip', state)}{/snippet}
        {#snippet children(report)}
          <PanelLaporan
            report={jastipSheet(report, businessName)}
            fileName={reportFileName('jastip', report.period)}
          />
        {/snippet}
      </TungguLaporan>
    {:else if key === 'pengeluaran'}
      <TungguLaporan report={data.pengeluaran}>
        {#snippet controls(state)}{@render range('pengeluaran', state)}{/snippet}
        {#snippet children(report)}
          <PanelLaporan
            report={spendingSheet(report, data.user.fullName)}
            fileName={reportFileName('pengeluaran', report.period)}
          />
        {/snippet}
      </TungguLaporan>
    {:else if key === 'pembukuan' && data.pembukuan}
      {#await data.pembukuan}
        <Kerangka shape="baris" lines={1} label={LABELS.loading} />
      {:then book}
        <PanelPembukuan {book} />
      {:catch}
        <PanelPembukuan book={null} />
      {/await}
    {/if}
  </div>
{/snippet}
