<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import { isFiltered } from '#lib/domain/daftar.ts';
  import { DOCUMENT_EMPTY, DOCUMENT_FIELDS, DOCUMENT_VIEW } from '#lib/features/daftar/dokumen.ts';
  import IsiDaftar from '#lib/features/daftar/IsiDaftar.svelte';
  import SaringDaftar from '#lib/features/daftar/SaringDaftar.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const PATH = '/app/dokumen';
</script>

<svelte:head>
  <title>Dokumen: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Dokumen"
  icon="segel"
  illustration="IL-08"
  tone="hijau"
  description="Perjanjian, adendum, dan berita acara yang melibatkan usaha Anda."
/>

<div class="mt-5 flex flex-col gap-5">
  <SaringDaftar label="Dokumen" fields={DOCUMENT_FIELDS} values={data.filters} clearHref={PATH} />
  <IsiDaftar
    result={data.documents}
    empty={DOCUMENT_EMPTY[data.role]}
    isFiltered={isFiltered(data.filters)}
    clearHref={PATH}
    view={DOCUMENT_VIEW}
    paging={{ filters: data.filters, pathname: PATH }}
  />
</div>
