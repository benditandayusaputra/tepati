<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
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

  let contentTone = $derived(isOfferIntact === false ? 'text-cap-merah' : 'text-cap-hijau');
  let sealTone = $derived(document.seal_intact ? 'text-cap-hijau' : 'text-cap-merah');
</script>

<section
  aria-labelledby="keaslian"
  class="overflow-hidden rounded-kartu bg-lembar shadow-md shadow-tinta/10"
>
  <div class="flex items-center gap-3 bg-hijau-lembut px-5 py-4">
    <span class="grid size-10 place-items-center rounded-ikon bg-lembar text-cap-hijau shadow-sm">
      <Ikon name="segel" size={22} />
    </span>
    <h2 id="keaslian" class="text-judul-kartu font-bold">Keaslian dokumen</h2>
  </div>
  <div class="flex flex-col gap-4 p-5 text-kecil">
    <p role="status" class="flex items-start gap-2 font-semibold {contentTone}">
      <Ikon name={isOfferIntact === false ? 'tutup' : 'segel'} size={18} />
      {#if isOfferIntact === null}
        Memeriksa isi dokumen di perangkat ini...
      {:else if isOfferIntact}
        Isi penawaran cocok dengan yang ditandatangani. Belum ada yang diubah sejak itu.
      {:else}
        Isi penawaran berbeda dari yang ditandatangani. Jangan menandatangani dan hubungi Tepati.
      {/if}
    </p>
    <p class="flex items-start gap-2 font-semibold {sealTone}">
      <Ikon name={document.seal_intact ? 'passkey' : 'tutup'} size={18} />
      {document.seal_intact
        ? 'Segel aman. Dokumen ini tersimpan apa adanya di Tepati.'
        : 'Segel tidak cocok. Kejadian ini sudah dicatat.'}
    </p>
    <div class="rounded-kontrol bg-kanvas p-3">
      <p class="font-semibold">Kode cek dokumen</p>
      <p class="mt-1 text-tinta-redup">
        Siapa pun bisa memastikan dokumen ini asli lewat halaman Cek dengan kode
        <a class="font-mono font-semibold" href="/cek/{document.verify_code}"
          >{document.verify_code}</a
        >.
      </p>
    </div>
  </div>
</section>
