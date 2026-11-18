<script lang="ts">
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

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Titipan</h1>
  {#if action}<Tombol href={action.href}>{action.label}</Tombol>{/if}
</div>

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
