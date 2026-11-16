<script lang="ts">
  import IsiDokumen from '#lib/features/dokumen/IsiDokumen.svelte';
  import PanelTandaTangan from '#lib/features/dokumen/PanelTandaTangan.svelte';
  import SidikDokumen from '#lib/features/dokumen/SidikDokumen.svelte';
  import { STATUS_LABELS } from '#lib/features/dokumen/types.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>{data.document.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">{data.document.kind_label}</h1>
<p class="mt-1 text-tinta-redup">
  <span class="font-mono">{data.document.number}</span>, {STATUS_LABELS[data.document.status]}
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <IsiDokumen document={data.document} />
  <div class="flex flex-col gap-6">
    <PanelTandaTangan document={data.document} />
    <SidikDokumen document={data.document} />
  </div>
</div>
