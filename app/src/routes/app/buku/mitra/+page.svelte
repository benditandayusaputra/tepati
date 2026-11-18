<script lang="ts">
  import { formatLocalDate } from '#lib/domain/dates.ts';
  import KartuSeimbang from '#lib/features/buku/KartuSeimbang.svelte';
  import LembarLabaToko from '#lib/features/buku/LembarLabaToko.svelte';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import { partnersWorkbook } from '#lib/features/buku/ekspor-laporan.ts';
  import { focusCause, profitSentence } from '#lib/features/buku/laba-toko.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import TombolExcel from '#lib/ui/TombolExcel.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let report = $derived(data.report);
  let hasPartners = $derived(report.partners.length > 0);
  let cause = $derived(focusCause(report));
  let periodLabel = $derived(
    `${formatLocalDate(data.period.from)} sampai ${formatLocalDate(data.period.to)}`,
  );
  let meta = $derived({
    businessName: data.book.name,
    period: data.period,
    today: data.book.today,
  });
</script>

<svelte:head>
  <title>Laba per toko: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Laba per toko</h1>
  <TombolExcel
    fileName="laba-per-toko-{data.period.from}-{data.period.to}.xlsx"
    build={() => partnersWorkbook(report, meta)}
  />
</div>
<PilihPeriode period={data.period} />

{#if !hasPartners}
  <div class="mt-7">
    <KeadaanKosong message="Belum ada jurnal bertanda toko mitra pada periode ini." />
  </div>
{:else}
  <p class="mt-7 max-w-[760px] text-judul font-bold">{profitSentence(report)}</p>
  {#if cause}<p class="mt-2 max-w-[720px] text-tinta-redup">{cause}</p>{/if}
{/if}

<div
  class="mt-7 grid grid-cols-[minmax(0,1fr)] gap-7 laptop:items-start {hasPartners
    ? 'laptop:grid-cols-[minmax(0,7fr)_minmax(0,5fr)]'
    : ''}"
>
  {#if hasPartners}
    <LembarLabaToko {report} {periodLabel} />
  {/if}
  <div class="grid grid-cols-[minmax(0,1fr)] gap-5 {hasPartners ? '' : 'laptop:grid-cols-2'}">
    <KartuSeimbang
      ratioPermil={data.statements.confirmed_ratio_permil}
      totalDebit={data.statements.trial.total_debit}
      totalCredit={data.statements.trial.total_credit}
      caption="Bagian pendapatan periode ini yang sudah disetujui toko."
    />
    <section aria-labelledby="rumus-laba" class="rounded-kartu bg-lembar p-[18px]">
      <h2 id="rumus-laba" class="font-bold">Cara menghitung</h2>
      <p class="mt-2 text-kecil text-tinta-redup">
        Penjualan dikurangi komisi toko, HPP, barang tak laku, selisih kiriman, dan biaya antar yang
        ditandai ke toko itu, ditambah kompensasi.
      </p>
    </section>
  </div>
</div>
