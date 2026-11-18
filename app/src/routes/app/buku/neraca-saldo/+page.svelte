<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import { trialWorkbook } from '#lib/features/buku/ekspor-buku.ts';
  import { TRIAL_COLUMNS, TRIAL_PAGE_SIZE, trialRows } from '#lib/features/buku/riwayat.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import TombolExcel from '#lib/ui/TombolExcel.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let isBalanced = $derived(data.trial.total_debit === data.trial.total_credit);
  let caption = $derived(isBalanced ? 'Seimbang' : 'Tidak seimbang');
  let tone = $derived<'umum' | 'bahaya'>(isBalanced ? 'umum' : 'bahaya');
  let meta = $derived({
    businessName: data.book.name,
    period: data.period,
    today: data.book.today,
  });
</script>

<svelte:head>
  <title>Neraca Saldo: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Neraca Saldo</h1>
  <TombolExcel
    fileName="neraca-saldo-{data.period.from}-{data.period.to}.xlsx"
    build={() => trialWorkbook(data.trial, meta)}
  />
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Saldo setiap akun dari awal pembukuan sampai akhir periode. Jumlah debit selalu sama dengan jumlah
  kredit. Pilih akun untuk membuka buku besarnya.
</p>
<PilihPeriode period={data.period} />
<dl class="mt-4 grid grid-cols-2 gap-2.5">
  <KartuKpi label="Jumlah debit" value={formatRupiah(data.trial.total_debit)} {caption} {tone} />
  <KartuKpi label="Jumlah kredit" value={formatRupiah(data.trial.total_credit)} {caption} {tone} />
</dl>
<div class="mt-4 rounded-kartu border border-garis-tipis bg-lembar p-5">
  <Tabel
    caption="Neraca saldo"
    columns={TRIAL_COLUMNS}
    rows={trialRows(data.trial, data.period)}
    isSearchable
    searchLabel="Cari akun"
    pageSize={TRIAL_PAGE_SIZE}
    emptyMessage="Belum ada saldo pada periode ini."
  />
</div>
