<script lang="ts">
  import { formatLocalDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { pageOf } from '#lib/domain/tabel.ts';
  import { accountLabel } from '#lib/features/buku/akun.ts';
  import { ledgerWorkbook } from '#lib/features/buku/ekspor-buku.ts';
  import { LEDGER_PAGE_SIZE } from '#lib/features/buku/riwayat.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import TabelHalaman from '#lib/ui/TabelHalaman.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TombolExcel from '#lib/ui/TombolExcel.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let options = $derived(
    data.accounts.map((account) => ({ value: account.code, label: accountLabel(account) })),
  );
  let label = $derived(
    options.find((option) => option.value === data.account)?.label ?? data.account,
  );
  let page = $state(1);
  let current = $derived(pageOf(data.ledger.rows, page, LEDGER_PAGE_SIZE));
  let closing = $derived(data.ledger.rows.at(-1)?.balance ?? data.ledger.opening);
  let meta = $derived({
    businessName: data.book.name,
    period: data.period,
    today: data.book.today,
  });
</script>

<svelte:head>
  <title>Buku Besar: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Buku Besar</h1>
  <TombolExcel
    fileName="buku-besar-{data.account}-{data.period.from}-{data.period.to}.xlsx"
    build={() => ledgerWorkbook(data.ledger, label, meta)}
  />
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Mutasi satu akun beserta saldonya. Akun induk ikut menampilkan subakunnya.
</p>
<form method="GET" class="mt-4 flex flex-wrap items-end gap-3">
  <Pilihan label="Akun" name="akun" {options} value={data.account} />
  <Isian label="Dari" name="dari" type="date" value={data.period.from} />
  <Isian label="Sampai" name="sampai" type="date" value={data.period.to} />
  <Tombol type="submit" variant="garis">Tampilkan</Tombol>
</form>
<dl class="mt-4 grid grid-cols-2 gap-2.5">
  <KartuKpi label="Saldo awal" value={formatRupiah(data.ledger.opening)} />
  <KartuKpi label="Saldo akhir" value={formatRupiah(closing)} />
</dl>
{#if data.ledger.rows.length === 0}
  <div class="mt-4"><KeadaanKosong message="Tidak ada mutasi pada periode ini." /></div>
{:else}
  <div class="mt-4 rounded-kartu border border-garis-tipis bg-lembar p-5">
    <div class="overflow-x-auto">
      <table class="w-full text-kecil">
        <caption class="sr-only">Mutasi {label}</caption>
        <thead>
          <tr class="text-left text-tinta-redup">
            <th scope="col" class="py-1 pr-3">Tanggal</th>
            <th scope="col" class="py-1 pr-3">Jurnal</th>
            <th scope="col" class="py-1 pr-3">Keterangan</th>
            <th scope="col" class="py-1 pr-3 text-right">Debit</th>
            <th scope="col" class="py-1 pr-3 text-right">Kredit</th>
            <th scope="col" class="py-1 text-right">Saldo</th>
          </tr>
        </thead>
        <tbody>
          {#each current.rows as row, index (row.entry_id + index)}
            <tr class="border-t border-garis-tipis">
              <td class="pr-3 whitespace-nowrap">{formatLocalDate(row.date)}</td>
              <td class="pr-3">
                <a
                  href="/app/buku/jurnal/{row.entry_id}"
                  class="inline-flex min-h-11 items-center font-semibold whitespace-nowrap angka"
                  >{row.number}</a
                >
              </td>
              <td class="pr-3">{row.description}</td>
              <td class="pr-3 text-right angka">{row.debit ? formatRupiah(row.debit) : ''}</td>
              <td class="pr-3 text-right angka">{row.credit ? formatRupiah(row.credit) : ''}</td>
              <td class="text-right angka">{formatRupiah(row.balance)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
  {#if current.pageCount > 1}
    <div class="mt-4">
      <TabelHalaman
        label="mutasi"
        page={current.page}
        pageCount={current.pageCount}
        onChange={(next) => (page = next)}
      />
    </div>
  {/if}
{/if}
