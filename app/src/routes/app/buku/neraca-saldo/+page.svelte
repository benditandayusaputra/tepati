<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Neraca Saldo: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Neraca Saldo</h1>
<PilihPeriode period={data.period} />
<div class="mt-6 max-w-3xl rounded-kartu bg-lembar p-5 shadow-lembar">
  <table class="w-full text-kecil">
    <caption class="sr-only">Saldo setiap akun pada periode</caption>
    <thead>
      <tr class="text-left text-tinta-redup">
        <th scope="col">Akun</th>
        <th scope="col" class="text-right">Debit</th>
        <th scope="col" class="text-right">Kredit</th>
      </tr>
    </thead>
    <tbody>
      {#each data.trial.rows as row (row.code)}
        <tr>
          <td>
            <a href="/app/buku/buku-besar?akun={row.code}" class="underline"
              >{row.code} {row.name}</a
            >
          </td>
          <td class="text-right font-mono">{row.debit ? formatRupiah(row.debit) : ''}</td>
          <td class="text-right font-mono">{row.credit ? formatRupiah(row.credit) : ''}</td>
        </tr>
      {/each}
    </tbody>
    <tfoot>
      <tr class="font-bold">
        <th scope="row" class="text-left">Jumlah</th>
        <td class="text-right font-mono">{formatRupiah(data.trial.total_debit)}</td>
        <td class="text-right font-mono">{formatRupiah(data.trial.total_credit)}</td>
      </tr>
    </tfoot>
  </table>
</div>
