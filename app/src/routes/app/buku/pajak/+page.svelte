<script lang="ts">
  import CatatanPajak from '#lib/features/buku/CatatanPajak.svelte';
  import PerluSetor from '#lib/features/buku/PerluSetor.svelte';
  import { cashOptions } from '#lib/features/buku/akun.ts';
  import { dueMonths, TAX_COLUMNS, taxKpis, taxRows } from '#lib/features/buku/pajak.ts';
  import { MONTHS_PAGE_SIZE } from '#lib/features/buku/riwayat.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  const YEARS_SHOWN = 2;
  const YEAR_LENGTH = 4;

  let { data }: PageProps = $props();
  let tax = $derived(data.tax);
  let message = $state('');
  let currentYear = $derived(Number(data.book.today.slice(0, YEAR_LENGTH)));
  let years = $derived(
    Array.from({ length: YEARS_SHOWN }, (_, index) => {
      const year = String(currentYear - index);
      return { value: year, label: year };
    }),
  );
</script>

<svelte:head>
  <title>PPh final UMKM: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-end justify-between gap-3">
  <h1 class="text-judul font-extrabold">PPh final UMKM</h1>
  <form method="GET" class="flex flex-wrap items-end gap-3">
    <Pilihan label="Tahun" name="tahun" options={years} value={String(tax.year)} />
    <Tombol type="submit" variant="garis">Tampilkan</Tombol>
  </form>
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Fitur bantu, bukan nasihat pajak. Peredaran bruto dihitung dari akun pendapatan usaha. Pastikan
  perlakuannya dengan petugas pajak, terutama penjualan titip jual dan upah jastip.
</p>

{#if !tax.is_eligible}
  <div class="mt-6">
    <KeadaanKosong
      message="Bentuk usaha CV, firma, PT biasa, BUMDes, dan lainnya tidak lagi bisa memakai PPh final UMKM sejak PP 20/2026. Perkiraan tidak dihitung."
    />
  </div>
{:else}
  <p role="status" class="mt-3 font-semibold">{message}</p>
  <div class="mt-3 flex flex-col gap-3">
    <CatatanPajak year={tax} />
  </div>
  <div
    class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]"
  >
    <PerluSetor
      months={dueMonths(tax)}
      cashOptions={cashOptions(data.accounts)}
      today={data.book.today}
      onDone={(text) => (message = text)}
    />
    <dl
      class="grid grid-cols-[minmax(0,1fr)] content-start gap-2.5 hp:grid-cols-3 laptop:grid-cols-1"
    >
      {#each taxKpis(tax) as kpi (kpi.key)}
        <KartuKpi label={kpi.label} value={kpi.value} caption={kpi.caption} tone={kpi.tone} />
      {/each}
    </dl>
  </div>
  <section
    aria-labelledby="rincian-pajak"
    class="mt-6 rounded-kartu border border-garis-tipis bg-lembar p-5"
  >
    <h2 id="rincian-pajak" class="text-judul-kartu font-bold">Rincian PPh final {tax.year}</h2>
    <div class="mt-3">
      <Tabel
        caption="Rincian PPh final {tax.year}"
        columns={TAX_COLUMNS}
        rows={taxRows(tax)}
        pageSize={MONTHS_PAGE_SIZE}
        emptyMessage="Belum ada masa pajak pada tahun ini."
      />
    </div>
  </section>
{/if}
