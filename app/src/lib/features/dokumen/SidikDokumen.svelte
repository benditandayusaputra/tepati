<script lang="ts">
  import { isContentIntact } from './signing.svelte';
  import type { DocumentDetail } from './types';

  interface Props {
    document: DocumentDetail;
  }

  let { document }: Props = $props();
  let isOfferIntact: boolean | null = $state(null);

  $effect(() => {
    void isContentIntact(document.offer_canonical, document.offer_hash).then((result) => {
      isOfferIntact = result;
    });
  });
</script>

<section aria-labelledby="sidik" class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="sidik" class="text-judul-kartu font-bold">Sidik dan segel</h2>
  <dl class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-2 text-kecil">
    <div>
      <dt class="font-semibold">Kode dokumen</dt>
      <dd class="font-mono">
        <a class="underline" href="/cek/{document.verify_code}">{document.verify_code}</a>
      </dd>
    </div>
    <div>
      <dt class="font-semibold">Hash penawaran</dt>
      <dd class="font-mono break-all">{document.offer_hash}</dd>
    </div>
    {#if document.document_hash}
      <div>
        <dt class="font-semibold">Hash dokumen</dt>
        <dd class="font-mono break-all">{document.document_hash}</dd>
      </div>
    {/if}
  </dl>
  <p
    class="mt-3 text-kecil font-semibold {isOfferIntact === false
      ? 'text-cap-merah'
      : 'text-cap-hijau'}"
    role="status"
  >
    {#if isOfferIntact === null}
      Memeriksa isi di perangkat ini...
    {:else if isOfferIntact}
      Isi penawaran cocok dengan hash yang ditandatangani.
    {:else}
      Isi penawaran tidak cocok dengan hash. Jangan menandatangani dan hubungi Tepati.
    {/if}
  </p>
  <p
    class="mt-1 text-kecil font-semibold {document.seal_intact
      ? 'text-cap-hijau'
      : 'text-cap-merah'}"
  >
    {document.seal_intact ? 'Segel utuh.' : 'Segel tidak cocok. Kejadian ini sudah dicatat.'}
  </p>
</section>
