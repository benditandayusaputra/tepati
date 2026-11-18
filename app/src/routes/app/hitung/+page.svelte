<script lang="ts">
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import {
    COUNT_ACTIONS,
    COUNT_EMPTY,
    COUNT_VIEW,
    countFields,
  } from '#lib/features/daftar/hitung.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import type { CountSummary } from '#lib/features/titip/records.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/hitung';
  let action = $derived(COUNT_ACTIONS[data.role]);
</script>

<svelte:head>
  <title>Hitung Sisa: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Hitung Sisa</h1>
  {#if action}<Tombol href={action.href}>{action.label}</Tombol>{/if}
</div>

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar
    label="Hitung Sisa"
    fields={countFields(data.partnerships)}
    values={data.filters}
    clearHref={PATH}
  />
  <IsiDaftar
    result={isPartnerRole(data.role) ? data.counts : rowsOf<CountSummary>([])}
    empty={COUNT_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={COUNT_VIEW}
    paging={{ filters: data.filters, pathname: PATH }}
  />
</div>
