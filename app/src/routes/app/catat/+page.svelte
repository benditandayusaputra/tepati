<script lang="ts">
  import PintuMitra from '#lib/features/titip/PintuMitra.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Catat: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Catat titipan dan hitungan</h1>
<p class="mt-1 mb-6 text-tinta-redup">
  Pilih mitra, lalu catat barang yang masuk atau hitung sisa di rak.
</p>
<PintuMitra
  partnerships={data.partnerships}
  primaryLabel="Titipan Masuk"
  primaryPath="/app/titipan/baru"
/>
