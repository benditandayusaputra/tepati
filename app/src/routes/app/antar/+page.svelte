<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import DaftarRencana from '#lib/features/antar/DaftarRencana.svelte';
  import MitraAntar from '#lib/features/antar/MitraAntar.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Antar: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Antar barang"
  icon="antar"
  illustration="IL-03"
  tone="jual"
  description="Pastikan toko siap menerima sebelum berangkat. Buat Surat Jalan dengan foto kirim sebelum barang berangkat."
/>
<div class="flex flex-col gap-8">
  <DaftarRencana plans={data.plans} />
  <MitraAntar partnerships={data.partnerships} />
</div>
