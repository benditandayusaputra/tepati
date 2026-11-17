<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import { permilLabel } from '#lib/features/buku/period.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Laba per toko: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Laba per toko</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Penjualan dikurangi komisi toko, HPP, barang tak laku, selisih kiriman, dan biaya antar yang
  ditandai ke toko itu, ditambah kompensasi.
</p>
<PilihPeriode period={data.period} />
<ul class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
  {#each data.partners as partner (partner.partnership_id)}
    <li class="flex flex-col gap-1 rounded-kartu bg-lembar p-4 shadow-lembar">
      <span class="font-bold">{partner.name}</span>
      <span class="text-kecil">Penjualan {formatRupiah(partner.sales)}</span>
      <span class="text-kecil font-semibold">
        Laba {formatRupiah(partner.profit)}, margin {permilLabel(partner.margin_permil)}
      </span>
    </li>
  {:else}
    <li class="rounded-kontrol bg-lembar p-4 text-kecil text-tinta-redup">
      Belum ada jurnal bertanda toko mitra pada periode ini.
    </li>
  {/each}
</ul>
