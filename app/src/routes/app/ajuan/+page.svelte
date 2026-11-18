<script lang="ts">
  import { isFiltered, rowsOf } from '#lib/domain/daftar.ts';
  import { PROPOSAL_EMPTY, PROPOSAL_FIELDS, PROPOSAL_VIEW } from '#lib/features/daftar/ajuan.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import { isPartnerRole } from '#lib/features/daftar/kosong.ts';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import type { ProposalSummary } from '#lib/features/titip/types.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/ajuan';
</script>

<svelte:head>
  <title>Ajuan: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Ajuan kerja sama</h1>
  <Tombol href="/cari/toko" variant="garis">Cari toko</Tombol>
</div>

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
