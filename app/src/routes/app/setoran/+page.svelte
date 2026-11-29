<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import TabHitungSetoran from '#lib/features/daftar/TabHitungSetoran.svelte';
  import {
    SETTLEMENT_EMPTY,
    SETTLEMENT_VIEW,
    settlementFields,
  } from '#lib/features/daftar/setoran.ts';
  import type { SettlementSummary } from '#lib/features/titip/records.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/setoran';
</script>

<svelte:head>
  <title>Setoran: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Setoran"
  icon="dompet"
  illustration="IL-07"
  tone="hijau"
  description="Tagihan hasil penjualan titipan, pembayaran, dan buktinya."
/>

<div class="mt-5 flex flex-col gap-5">
  <TabHitungSetoran currentHref="/app/setoran" />
  <SaringDaftar
    label="Setoran"
    fields={settlementFields(data.partnerships)}
    values={data.filters}
    clearHref={PATH}
  />
  <IsiDaftar
    result={isPartnerRole(data.role) ? data.settlements : rowsOf<SettlementSummary>([])}
    empty={SETTLEMENT_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={SETTLEMENT_VIEW}
    paging={{ filters: data.filters, pathname: PATH }}
  />
</div>
