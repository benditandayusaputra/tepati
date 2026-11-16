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
  <h2 id="cara-periksa" class="text-judul-kartu font-bold">Cara memeriksa segel</h2>
  <ol class="mt-2 list-decimal pl-5 text-isi">
    <li>Setiap tanda tangan dicatat sebagai entri segel berurutan per kemitraan atau pesanan.</li>
    <li>
      Entri berisi hash isi kanonik, nomor dokumen, pelaku, waktu server, dan hash entri sebelumnya,
      lalu ditandatangani dengan kunci Ed25519 platform.
    </li>
    <li>
      Siapa pun bisa mencocokkan tanda tangan entri dengan kunci publik di bawah. Entri yang diubah
      atau dihapus memutus rantai dan terdeteksi.
    </li>
  </ol>
  <h3 class="mt-4 font-bold">Kunci publik</h3>
  <ul class="mt-2 flex flex-col gap-2">
    {#each data.keys as key (key.key_id)}
      <li class="rounded-kontrol bg-lembar p-3 font-mono text-kecil break-all">
        {key.key_id} ({key.algorithm}): {key.public_key}
      </li>
    {/each}
  </ul>
</section>
