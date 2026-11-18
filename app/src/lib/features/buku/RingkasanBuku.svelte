<script lang="ts">
  import { formatLocalDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import GrafikKolom from '#lib/ui/GrafikKolom.svelte';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import KartuSeimbang from './KartuSeimbang.svelte';
  import { monthPoints, summaryKpis } from './ringkasan';
  import type { Book } from './types';
  import type { BookSummary } from './types-laporan';

  interface Props {
    summary: BookSummary;
    role: Book['role'];
  }

  let { summary, role }: Props = $props();
  let kpis = $derived(summaryKpis(summary, role));
</script>

<section aria-labelledby="ringkasan-buku" class="mt-6">
  <h2 id="ringkasan-buku" class="text-judul-kartu font-bold">Ringkasan bulan ini</h2>
  <p class="text-kecil text-tinta-redup">
    {formatLocalDate(summary.period.from)} sampai {formatLocalDate(summary.period.to)}
  </p>
  <dl class="mt-3 grid grid-cols-2 gap-2.5 tablet:grid-cols-3">
    {#each kpis as kpi (kpi.key)}
      <KartuKpi label={kpi.label} value={kpi.value} caption={kpi.caption} tone={kpi.tone} />
    {/each}
  </dl>
  <div
    class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,7fr)_minmax(0,5fr)]"
  >
    <GrafikKolom
      title="Pendapatan usaha 6 bulan"
      headingLevel={3}
      points={monthPoints(summary.months)}
      formatValue={formatRupiah}
      labelHeader="Bulan"
      valueHeader="Pendapatan"
      emptyMessage="Belum ada pendapatan 6 bulan terakhir."
    />
    <KartuSeimbang
      ratioPermil={summary.confirmed_ratio_permil}
      totalDebit={summary.trial_debit}
      totalCredit={summary.trial_credit}
      caption="Bagian pendapatan bulan ini yang sudah disetujui pihak lawan."
    />
  </div>
</section>
