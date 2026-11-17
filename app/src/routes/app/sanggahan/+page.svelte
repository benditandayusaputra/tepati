<script lang="ts">
  import DaftarSanggahan from '#lib/features/sanggahan/DaftarSanggahan.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Sanggahan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Sanggahan</h1>
<div class="mt-6"><DaftarSanggahan disputes={data.disputes} /></div>
