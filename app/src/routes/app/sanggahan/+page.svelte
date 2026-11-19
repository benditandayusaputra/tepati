<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import { DISPUTE_EMPTY, DISPUTE_VIEW, disputeFields } from '#lib/features/daftar/sanggahan.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import type { DisputeSummary } from '#lib/features/sanggahan/types.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/sanggahan';
</script>

<svelte:head>
  <title>Sanggahan: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Sanggahan"
  icon="masalah-sisa"
  tone="jual"
  description="Selisih yang diajukan salah satu pihak dan jalan penyelesaiannya."
/>

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar
    label="Sanggahan"
    fields={disputeFields(data.partnerships)}
    values={data.filters}
    clearHref={PATH}
  />
  <IsiDaftar
    result={isPartnerRole(data.role) ? data.disputes : rowsOf<DisputeSummary>([])}
    empty={DISPUTE_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={DISPUTE_VIEW}
    paging={{ filters: data.filters, pathname: PATH }}
  />
</div>
