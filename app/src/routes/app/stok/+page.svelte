<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import { stockByProduct } from '#lib/domain/stok.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import {
    PARTNER_STOCK_VIEW,
    PRODUCT_STOCK_VIEW,
    STOCK_EMPTY,
    stockFields,
  } from '#lib/features/daftar/stok.ts';
  import type { ListView } from '#lib/features/daftar/types.ts';
  import type { TableRow } from '#lib/domain/tabel.ts';
  import type { Holding } from '#lib/features/titip/types.ts';
  import Tabel from '#lib/ui/Tabel.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/stok';

  function unitsOf(holdings: Holding[]): number {
    return holdings.reduce((sum, holding) => sum + holding.units, 0);
  }

  function partnersOf(holdings: Holding[]): number {
    return new Set(holdings.map((holding) => holding.partnership_id)).size;
  }
</script>

<svelte:head>
  <title>Stok: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Stok titipan"
  icon="hitung-sisa"
  illustration="IL-05"
  tone="umum"
  description="Jumlah barang titipan per mitra, dari kiriman sampai terjual atau kembali."
/>

{#snippet card(view: ListView<never>, rows: TableRow[])}
  <section
    aria-label={view.caption}
    class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-md shadow-tinta/10 laptop:p-5"
  >
    <h2 class="text-judul-kartu font-bold">{view.caption}</h2>
    <Tabel
      caption={view.caption}
      columns={view.columns}
      {rows}
      thumbnailIcon={view.thumbnailIcon}
    />
  </section>
{/snippet}

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar
    label="Stok"
    fields={stockFields(data.partnerships)}
    values={data.filters}
    clearHref={PATH}
  />
  <IsiDaftar
    result={isPartnerRole(data.role) ? data.holdings : rowsOf<Holding>([])}
    empty={STOCK_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
  >
    {#snippet content(holdings)}
      <div class="flex flex-col gap-5">
        <p role="status" class="text-tinta-redup">
          {unitsOf(holdings)} unit di {partnersOf(holdings)} mitra.
        </p>
        {@render card(PRODUCT_STOCK_VIEW, stockByProduct(holdings).map(PRODUCT_STOCK_VIEW.rowOf))}
        {@render card(PARTNER_STOCK_VIEW, holdings.map(PARTNER_STOCK_VIEW.rowOf))}
      </div>
    {/snippet}
  </IsiDaftar>
</div>
