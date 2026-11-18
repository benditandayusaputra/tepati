<script lang="ts">
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import {
    PARTNERSHIP_EMPTY,
    PARTNERSHIP_FIELDS,
    PARTNERSHIP_VIEW,
  } from '#lib/features/daftar/mitra.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import type { PartnershipSummary } from '#lib/features/titip/types.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/mitra';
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

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar label="Mitra" fields={PARTNERSHIP_FIELDS} values={data.filters} clearHref={PATH} />
  <IsiDaftar
    result={isPartnerRole(data.role) ? data.partnerships : rowsOf<PartnershipSummary>([])}
    empty={PARTNERSHIP_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={PARTNERSHIP_VIEW}
  />
</div>
