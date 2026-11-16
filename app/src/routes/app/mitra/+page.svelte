<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { PARTNERSHIP_STATUS } from '#lib/features/titip/labels.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Mitra: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Mitra</h1>
  <div class="flex flex-wrap gap-2">
    <Tombol href="/app/ajuan" variant="garis">Ajuan</Tombol>
    <Tombol href="/app/stok" variant="garis">Stok</Tombol>
  </div>
</div>

{#if data.partnerships.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4 text-tinta-redup">
    Belum ada mitra. Cari toko lalu ajukan kerja sama, atau tunggu ajuan dari penitip.
  </p>
{:else}
  <ul class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each data.partnerships as partnership (partnership.id)}
      <li>
        <a
          href="/app/mitra/{partnership.id}"
          class="flex min-h-11 items-center gap-4 rounded-kartu bg-lembar p-4 no-underline shadow-lembar hover:outline-2"
        >
          <IkonTile name="mitra" />
          <span class="flex min-w-0 flex-col">
            <span class="font-bold">{partnership.partner_name}</span>
            <span class="text-kecil text-tinta-redup">
              {PARTNERSHIP_STATUS[partnership.status]}, stok {partnership.stock_units} unit, belum lunas
              {formatRupiah(partnership.unpaid_amount)}
              {#if partnership.open_disputes > 0}, {partnership.open_disputes} sanggahan terbuka{/if}
            </span>
          </span>
        </a>
      </li>
    {/each}
  </ul>
{/if}
