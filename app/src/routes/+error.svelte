<script lang="ts">
  import { page } from '$app/state';
  import Merek from '#lib/ui/Merek.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
</script>

<svelte:head>
  <title>Halaman tidak tersedia: Tepati</title>
</svelte:head>

<main class="wadah flex min-h-dvh flex-col items-start justify-center gap-4 py-10">
  <Merek />
  <h1 class="text-judul font-extrabold">
    {page.status === 404 ? 'Halaman tidak ditemukan.' : 'Terjadi kesalahan di sistem.'}
  </h1>
  <p class="max-w-[60ch] text-tinta-redup">
    {page.status === 404
      ? 'Periksa lagi alamatnya, atau kembali ke beranda.'
      : 'Coba muat ulang halaman ini sebentar lagi.'}
  </p>
  <Tombol href="/">Kembali ke beranda</Tombol>
</main>
