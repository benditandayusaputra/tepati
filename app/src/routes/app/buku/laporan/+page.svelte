<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import ArusKas from '#lib/features/buku/ArusKas.svelte';
  import CatatanLaporan from '#lib/features/buku/CatatanLaporan.svelte';
  import LabaRugi from '#lib/features/buku/LabaRugi.svelte';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import PosisiKeuangan from '#lib/features/buku/PosisiKeuangan.svelte';
  import TerbitkanLaporan from '#lib/features/buku/TerbitkanLaporan.svelte';
  import { cashFlowSentence } from '#lib/features/buku/arus-kas.ts';
  import { statementsWorkbook } from '#lib/features/buku/ekspor-laporan.ts';
  import { permilLabel } from '#lib/features/buku/period.ts';
  import { bucketLabels } from '#lib/features/buku/umur.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import TombolExcel from '#lib/ui/TombolExcel.svelte';
  import type { PageProps } from './$types';

  const TABS = [
    { key: 'laba-posisi', label: 'Laba rugi dan posisi' },
    { key: 'arus-kas', label: 'Arus kas' },
    { key: 'catatan', label: 'Catatan' },
  ];

  let { data }: PageProps = $props();
  let flow = $derived(data.cashFlow);
  let meta = $derived({
    businessName: data.book.name,
    period: data.period,
    today: data.book.today,
  });

  function build() {
    return statementsWorkbook(
      { statements: data.statements, cashFlow: data.cashFlow, notes: data.notes },
      meta,
    );
  }
</script>

<svelte:head>
  <title>Laporan keuangan: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Laporan keuangan</h1>
  <TombolExcel fileName="laporan-keuangan-{data.period.from}-{data.period.to}.xlsx" {build} />
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Disusun menurut SAK EMKM dari {data.statements.entry_count} jurnal. Rasio terkonfirmasi
  {permilLabel(data.statements.confirmed_ratio_permil)}.
</p>
<PilihPeriode period={data.period} />

<div class="mt-6">
  <TabPilihan label="Jenis laporan" tabs={TABS}>
    {#snippet panel(selected)}
      {#if selected === 'arus-kas'}
        <div
          class="grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,7fr)_minmax(0,5fr)]"
        >
          <ArusKas {flow} />
          <div class="flex flex-col gap-3">
            <p class="text-tinta-redup">{cashFlowSentence(flow)}</p>
            <dl class="grid grid-cols-[minmax(0,1fr)] gap-2.5 hp:grid-cols-3 laptop:grid-cols-1">
              <KartuKpi label="Kas dan bank awal" value={formatRupiah(flow.beginning)} />
              <KartuKpi
                label="Perubahan bersih"
                value={formatRupiah(flow.net_change)}
                caption={flow.net_change < 0 ? 'Kas berkurang' : undefined}
                tone={flow.net_change < 0 ? 'bahaya' : 'umum'}
              />
              <KartuKpi label="Kas dan bank akhir" value={formatRupiah(flow.ending)} />
            </dl>
          </div>
        </div>
      {:else if selected === 'catatan'}
        <CatatanLaporan
          notes={data.notes}
          role={data.book.role}
          bucketLabels={bucketLabels(data.notes.bucket_days)}
        />
      {:else}
        <div class="grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-2">
          <LabaRugi income={data.statements.income} />
          <PosisiKeuangan position={data.statements.position} />
        </div>
      {/if}
    {/snippet}
  </TabPilihan>
</div>

<TerbitkanLaporan period={data.period} />
