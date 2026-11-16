<script lang="ts">
  import KotakTugas from '#lib/features/tugas/KotakTugas.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Kotak Tugas: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Kotak Tugas</h1>
<p class="mt-1 mb-6 text-tinta-redup">
  {data.inbox.open_count} hal menunggu tindakan Anda, diurutkan dari tenggat terdekat.
</p>
<KotakTugas tasks={data.inbox.tasks} serverTime={data.inbox.server_time} />
