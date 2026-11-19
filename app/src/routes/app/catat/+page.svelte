<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import PintuMitra from '#lib/features/titip/PintuMitra.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Catat: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Catat titipan dan hitungan"
  icon="catat"
  illustration="IL-05"
  tone="umum"
  description="Pilih mitra, lalu catat barang yang masuk atau hitung sisa di rak."
/>
<PintuMitra
  partnerships={data.partnerships}
  primaryLabel="Titipan Masuk"
  primaryPath="/app/titipan/baru"
/>
