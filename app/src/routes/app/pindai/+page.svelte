<script lang="ts">
  import PindaiKonfirmasi from '#lib/features/klg/PindaiKonfirmasi.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Pindai: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Pindai Konfirmasi Langsung</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Pindai QR di HP mitra, periksa ringkasannya, lalu tunjukkan kode balasan. Bisa tanpa sinyal
  setelah halaman ini dibuka sekali.
</p>
<div class="mt-6 max-w-md"><PindaiKonfirmasi partners={data.partners} /></div>
