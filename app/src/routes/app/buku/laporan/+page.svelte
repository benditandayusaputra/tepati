<script lang="ts">
  import ArusKas from '#lib/features/buku/ArusKas.svelte';
  import CatatanLaporan from '#lib/features/buku/CatatanLaporan.svelte';
  import LabaRugi from '#lib/features/buku/LabaRugi.svelte';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import PosisiKeuangan from '#lib/features/buku/PosisiKeuangan.svelte';
  import RingkasanKeuangan from '#lib/features/buku/RingkasanKeuangan.svelte';
  import TerbitkanLaporan from '#lib/features/buku/TerbitkanLaporan.svelte';
  import { cashFlowSentence } from '#lib/features/buku/arus-kas.ts';
  import { statementsWorkbook } from '#lib/features/buku/ekspor-laporan.ts';
  import { SUMMARY_LABELS } from '#lib/features/buku/labels-keuangan.ts';
  import { asOfCaption, periodCaption } from '#lib/features/buku/lembar-keuangan.ts';
  import { permilLabel } from '#lib/features/buku/period.ts';
  import { bucketLabels } from '#lib/features/buku/umur.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TombolExcel from '#lib/ui/TombolExcel.svelte';
  import type { PageProps } from './$types';

  const TABS = [
    { key: 'laba-posisi', label: 'Laba rugi dan posisi' },
    { key: 'arus-kas', label: 'Arus kas' },
    { key: 'catatan', label: 'Catatan' },
  ];
  const PRINT_ICON_SIZE = 18;

  let { data }: PageProps = $props();
  let comparison = $derived(data.comparison);
  let previousPeriod = $derived(comparison?.period ?? null);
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
  <div class="flex flex-wrap gap-2 print:hidden">
    <TombolExcel fileName="laporan-keuangan-{data.period.from}-{data.period.to}.xlsx" {build} />
    <Tombol variant="garis" onclick={() => window.print()}>
      <Ikon name="laporan" size={PRINT_ICON_SIZE} />
      {SUMMARY_LABELS.print}
    </Tombol>
  </div>
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Disusun menurut SAK EMKM dari {data.statements.entry_count} jurnal untuk
  {periodCaption(data.period, previousPeriod)}. Rasio terkonfirmasi
  {permilLabel(data.statements.confirmed_ratio_permil)}.
</p>
<div class="print:hidden"><PilihPeriode period={data.period} /></div>

<div class="mt-6 flex flex-col gap-5">
  <RingkasanKeuangan
    statements={data.statements}
    previous={comparison?.statements ?? null}
    flow={data.cashFlow}
    previousFlow={comparison?.cashFlow ?? null}
  />
  <TabPilihan label="Jenis laporan" tabs={TABS}>
    {#snippet panel(selected)}
      {#if selected === 'arus-kas'}
        <div class="flex flex-col gap-3">
          <p class="text-tinta-redup">{cashFlowSentence(data.cashFlow)}</p>
          <ArusKas
            flow={data.cashFlow}
            previous={comparison?.cashFlow ?? null}
            caption={periodCaption(data.period, previousPeriod)}
          />
        </div>
      {:else if selected === 'catatan'}
        <CatatanLaporan
          notes={data.notes}
          role={data.book.role}
          bucketLabels={bucketLabels(data.notes.bucket_days)}
        />
      {:else}
        <div class="grid grid-cols-[minmax(0,1fr)] gap-5 desktop:grid-cols-2">
          <LabaRugi
            income={data.statements.income}
            previous={comparison?.statements.income ?? null}
            caption={periodCaption(data.period, previousPeriod)}
          />
          <PosisiKeuangan
            position={data.statements.position}
            previous={comparison?.statements.position ?? null}
            caption={asOfCaption(data.period, previousPeriod)}
          />
        </div>
      {/if}
    {/snippet}
  </TabPilihan>
</div>

<div class="print:hidden"><TerbitkanLaporan period={data.period} /></div>
