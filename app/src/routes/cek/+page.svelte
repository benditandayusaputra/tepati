<script lang="ts">
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Cek Dokumen: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Cek Dokumen</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Masukkan kode dokumen 16 karakter yang tercetak di setiap halaman PDF, atau pindai QR-nya.
</p>

<form method="POST" class="mt-6 flex max-w-[480px] flex-col gap-3">
  <Isian
    label="Kode dokumen"
    name="code"
    required
    autocomplete="off"
    placeholder="ABCD-EFGH-IJKL-MNOP"
  />
  <Tombol type="submit">Cek</Tombol>
</form>

<section aria-labelledby="cara-periksa" class="mt-10 max-w-[720px]">
  <h2 id="cara-periksa" class="text-judul-kartu font-bold">Kenapa dokumen Tepati bisa dipercaya</h2>
  <ol class="mt-2 list-decimal pl-5 text-isi">
    <li>Setiap tanda tangan dicatat berurutan, seperti buku catatan yang halamannya bernomor.</li>
    <li>
      Setiap catatan menyimpan sidik isi dokumen dan tersambung ke catatan sebelumnya, lalu dikunci
      dengan tanda tangan digital Tepati.
    </li>
    <li>
      Bila ada catatan yang diubah atau dihapus, sambungannya putus sehingga langsung ketahuan.
    </li>
  </ol>
  <details class="mt-4 rounded-kontrol bg-lembar p-3">
    <summary class="min-h-11 font-bold">Rincian teknis untuk pemeriksa</summary>
    <p class="mt-2 text-kecil text-tinta-redup">
      Entri segel ditandatangani dengan kunci Ed25519. Kunci publiknya:
    </p>
    <ul class="mt-2 flex flex-col gap-2">
      {#each data.keys as key (key.key_id)}
        <li class="rounded-kontrol bg-kanvas p-3 font-mono text-kecil break-all">
          {key.key_id} ({key.algorithm}): {key.public_key}
        </li>
      {/each}
    </ul>
  </details>
</section>
