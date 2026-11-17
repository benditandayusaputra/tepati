<script lang="ts">
  import DaftarRencana from '#lib/features/antar/DaftarRencana.svelte';
  import MitraAntar from '#lib/features/antar/MitraAntar.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Antar: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Antar barang</h1>
<p class="mt-1 mb-6 max-w-[60ch] text-tinta-redup">
  Pastikan toko siap menerima sebelum berangkat. Buat Surat Jalan dengan foto kirim sebelum barang
  berangkat.
</p>
<div class="flex flex-col gap-8">
  <DaftarRencana plans={data.plans} />
  <MitraAntar partnerships={data.partnerships} />
</div>
