<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import AktifkanBuku from '#lib/features/buku/AktifkanBuku.svelte';
  import { permilLabel } from '#lib/features/buku/period.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const LINKS = [
    {
      href: '/app/buku/catat',
      label: 'Catat transaksi',
      roles: ['CONSIGNOR', 'STORE', 'JASTIPER'],
    },
    {
      href: '/app/buku/laporan',
      label: 'Laporan keuangan',
      roles: ['CONSIGNOR', 'STORE', 'JASTIPER'],
    },
    { href: '/app/buku/jurnal', label: 'Jurnal Umum', roles: ['CONSIGNOR', 'STORE', 'JASTIPER'] },
    {
      href: '/app/buku/neraca-saldo',
      label: 'Neraca Saldo',
      roles: ['CONSIGNOR', 'STORE', 'JASTIPER'],
    },
    {
      href: '/app/buku/buku-besar',
      label: 'Buku Besar',
      roles: ['CONSIGNOR', 'STORE', 'JASTIPER'],
    },
    { href: '/app/buku/bahan', label: 'Bahan', roles: ['CONSIGNOR'] },
    { href: '/app/buku/produksi', label: 'Resep dan produksi', roles: ['CONSIGNOR'] },
    { href: '/app/buku/mitra', label: 'Laba per toko', roles: ['CONSIGNOR'] },
    { href: '/app/buku/aset', label: 'Aset tetap', roles: ['CONSIGNOR', 'STORE', 'JASTIPER'] },
    {
      href: '/app/buku/saldo-awal',
      label: 'Saldo awal',
      roles: ['CONSIGNOR', 'STORE', 'JASTIPER'],
    },
    {
      href: '/app/buku/tutup',
      label: 'Tutup buku bulan',
      roles: ['CONSIGNOR', 'STORE', 'JASTIPER'],
    },
  ];
  let links = $derived(LINKS.filter((link) => link.roles.includes(data.book.role)));
</script>

<svelte:head>
  <title>Buku: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Buku {data.book.name}</h1>

{#if !data.book.is_active}
  <AktifkanBuku book={data.book} />
{:else if data.statements}
  <section
    aria-labelledby="ringkasan-buku"
    class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-3"
  >
    <h2 id="ringkasan-buku" class="sr-only">Ringkasan bulan ini</h2>
    <div class="rounded-kartu bg-lembar p-5 shadow-lembar">
      <p class="text-kecil text-tinta-redup">Pendapatan usaha bulan ini</p>
      <p class="font-mono text-judul-kartu font-bold">
        {formatRupiah(data.statements.income.total_revenue)}
      </p>
    </div>
    <div class="rounded-kartu bg-lembar p-5 shadow-lembar">
      <p class="text-kecil text-tinta-redup">Laba bersih bulan ini</p>
      <p class="font-mono text-judul-kartu font-bold">
        {formatRupiah(data.statements.income.net_profit)}
      </p>
    </div>
    <div class="rounded-kartu bg-lembar p-5 shadow-lembar">
      <p class="text-kecil text-tinta-redup">Rasio terkonfirmasi</p>
      <p class="font-mono text-judul-kartu font-bold">
        {permilLabel(data.statements.confirmed_ratio_permil)}
      </p>
    </div>
  </section>
  <nav aria-label="Menu buku" class="mt-6">
    <ul class="grid grid-cols-[minmax(0,1fr)] gap-2 tablet:grid-cols-3">
      {#each links as link (link.href)}
        <li>
          <a
            href={link.href}
            class="flex min-h-11 items-center rounded-kontrol bg-lembar px-4 font-semibold shadow-lembar"
          >
            {link.label}
          </a>
        </li>
      {/each}
    </ul>
  </nav>
{/if}
