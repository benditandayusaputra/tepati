<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import { DROP_ACTIONS, DROP_EMPTY, DROP_VIEW, dropFields } from '#lib/features/daftar/titipan.ts';
  import type { DropSummary } from '#lib/features/titip/records.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/titipan';
  let action = $derived(DROP_ACTIONS[data.role]);
</script>

<svelte:head>
  <title>Titipan: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Titipan"
  icon="kotak"
  illustration="IL-04"
  tone="jual"
  description="Barang yang dikirim ke toko, lengkap dengan Surat Jalan dan foto serah terima."
>
  {#snippet actions()}
    {#if action}<Tombol href={action.href}>{action.label}</Tombol>{/if}
  {/snippet}
</KepalaHalaman>

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar
    label="Titipan"
    fields={dropFields(data.partnerships)}
    values={data.filters}
    clearHref={PATH}
  />
  <IsiDaftar
    result={isPartnerRole(data.role) ? data.drops : rowsOf<DropSummary>([])}
    empty={DROP_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={DROP_VIEW}
    paging={{ filters: data.filters, pathname: PATH }}
  />
</div>
