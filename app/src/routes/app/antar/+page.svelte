<script lang="ts">
  import PintuMitra from '#lib/features/titip/PintuMitra.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Antar: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Antar barang</h1>
<p class="mt-1 mb-6 text-tinta-redup">
  Buat Surat Jalan dengan foto kirim sebelum barang berangkat.
</p>
<PintuMitra
  partnerships={data.partnerships}
  primaryLabel="Buat Surat Jalan"
  primaryPath="/app/titipan/surat-jalan"
/>
