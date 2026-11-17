<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let options = $derived(
    data.accounts.map((account) => ({
      value: account.code,
      label: `${account.code} ${account.name}`,
    })),
  );
</script>

<svelte:head>
  <title>Buku Besar: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Buku Besar</h1>
<form method="GET" class="mt-4 flex flex-wrap items-end gap-3">
  <Pilihan label="Akun" name="akun" {options} value={data.account} />
  <Isian label="Dari" name="dari" type="date" value={data.period.from} />
  <Isian label="Sampai" name="sampai" type="date" value={data.period.to} />
  <Tombol type="submit" variant="garis">Tampilkan</Tombol>
</form>
<div class="mt-6 max-w-4xl rounded-kartu bg-lembar p-5 shadow-lembar">
  <p class="text-kecil">Saldo awal {formatRupiah(data.ledger.opening)}</p>
  <table class="mt-2 w-full text-kecil">
    <caption class="sr-only">Mutasi akun {data.account}</caption>
    <thead>
      <tr class="text-left text-tinta-redup">
        <th scope="col">Tanggal</th>
        <th scope="col">Jurnal</th>
        <th scope="col">Keterangan</th>
        <th scope="col" class="text-right">Debit</th>
        <th scope="col" class="text-right">Kredit</th>
        <th scope="col" class="text-right">Saldo</th>
      </tr>
    </thead>
    <tbody>
      {#each data.ledger.rows as row, index (row.entry_id + index)}
        <tr>
          <td>{row.date}</td>
          <td
            ><a href="/app/buku/jurnal/{row.entry_id}" class="font-mono underline">{row.number}</a
            ></td
          >
          <td>{row.description}</td>
          <td class="text-right font-mono">{row.debit ? formatRupiah(row.debit) : ''}</td>
          <td class="text-right font-mono">{row.credit ? formatRupiah(row.credit) : ''}</td>
          <td class="text-right font-mono">{formatRupiah(row.balance)}</td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>
