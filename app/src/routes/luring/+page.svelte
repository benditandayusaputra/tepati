<script lang="ts">
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
</script>

<svelte:head>
  <title>Sedang luring: Tepati</title>
</svelte:head>

<main
  class="wadah grid min-h-dvh grid-cols-[minmax(0,1fr)] items-center gap-8 py-10 laptop:grid-cols-2"
>
  <div class="flex flex-col items-start gap-4">
    <Merek />
    <h1 class="text-judul font-extrabold">Kamu sedang luring.</h1>
    <p class="max-w-[60ch] text-tinta-redup">
      Halaman ini belum pernah dibuka di HP ini, jadi belum tersimpan. Hitung Sisa, Titipan Masuk,
      dan bukti terima tetap bisa dicatat dari halaman yang sudah pernah dibuka, lalu terkirim
      sendiri saat sinyal kembali.
    </p>
    <div class="flex flex-wrap gap-3">
      <Tombol href="/app">Buka beranda aplikasi</Tombol>
      <Tombol href="/app/antrean" variant="garis">Lihat antrean</Tombol>
    </div>
  </div>
  <div class="max-w-[420px]"><Ilustrasi id="IL-15" isDecorative /></div>
</main>
