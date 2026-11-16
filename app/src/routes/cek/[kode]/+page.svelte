<script lang="ts">
  import CocokkanPDF from '#lib/features/dokumen/CocokkanPDF.svelte';
  import { STATUS_LABELS } from '#lib/features/dokumen/types.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const NUMBERING_ZONE = 'Asia/Jakarta';
</script>

<svelte:head>
  <title>Cek Dokumen {data.code}: Tepati</title>
</svelte:head>

{#if !data.document}
  <h1 class="text-judul font-extrabold">Dokumen tidak ditemukan</h1>
  <p class="mt-2 max-w-[60ch]">
    Kode <span class="font-mono">{data.code}</span> tidak terdaftar. Periksa lagi kode di kaki halaman
    PDF.
  </p>
  <Tombol class="mt-4" variant="garis" href="/cek">Cek kode lain</Tombol>
{:else}
  {@const document = data.document}
  <div class="flex flex-wrap items-start justify-between gap-4">
    <div>
      <h1 class="text-judul font-extrabold">{document.kind_label}</h1>
      <p class="mt-1 font-mono">{document.number}</p>
    </div>
    {#if document.status === 'EFFECTIVE'}
      <Cap text="ASLI" label="Dokumen terdaftar dan berlaku" color="hijau" />
    {/if}
  </div>

  <div class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-2">
    <section aria-labelledby="rincian" class="rounded-kartu bg-lembar p-5 shadow-lembar">
      <h2 id="rincian" class="text-judul-kartu font-bold">Rincian</h2>
      <dl class="mt-3 flex flex-col gap-2 text-kecil">
        <div>
          <dt class="font-semibold">Status</dt>
          <dd>{STATUS_LABELS[document.status]}</dd>
        </div>
        <div>
          <dt class="font-semibold">Para pihak</dt>
          <dd>{document.party_names.join(' dan ')}</dd>
        </div>
        {#each document.signatures as signature (signature.label)}
          <div>
            <dt class="font-semibold">Tanda tangan {signature.label.toLowerCase()}</dt>
            <dd>
              {signature.org_name}, {formatDateTimeInZone(signature.signed_at, NUMBERING_ZONE)}
            </dd>
          </div>
        {/each}
        {#if document.document_hash}
          <div>
            <dt class="font-semibold">Hash dokumen</dt>
            <dd class="font-mono break-all">{document.document_hash}</dd>
          </div>
        {/if}
        {#if document.pdf_sha256}
          <div>
            <dt class="font-semibold">Hash PDF resmi</dt>
            <dd class="font-mono break-all">{document.pdf_sha256}</dd>
          </div>
        {/if}
      </dl>
    </section>
    {#if document.pdf_sha256}
      <CocokkanPDF expectedHash={document.pdf_sha256} />
    {/if}
  </div>
{/if}
