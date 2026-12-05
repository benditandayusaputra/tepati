<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import {
    PROPOSAL_EMPTY,
    PROPOSAL_FIELDS,
    PROPOSAL_FIND,
    PROPOSAL_VIEW,
  } from '#lib/features/daftar/ajuan.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import type { ProposalSummary } from '#lib/features/titip/types.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/ajuan';
  let find = $derived(PROPOSAL_FIND[data.role]);
</script>

<svelte:head>
  <title>Ajuan: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Ajuan kerja sama"
  icon="perjanjian"
  illustration="IL-02"
  tone="umum"
  description="Penawaran syarat titip jual yang dikirim dan diterima usaha Anda."
>
  {#snippet actions()}
    {#if find}<Tombol href={find.href} variant="garis">{find.label}</Tombol>{/if}
  {/snippet}
</KepalaHalaman>

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar label="Ajuan" fields={PROPOSAL_FIELDS} values={data.filters} clearHref={PATH} />
  <IsiDaftar
    result={isPartnerRole(data.role) ? data.proposals : rowsOf<ProposalSummary>([])}
    empty={PROPOSAL_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={PROPOSAL_VIEW}
  />
</div>
