<script lang="ts">
  import KartuSesi from '#lib/features/publik/KartuSesi.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Cari jastip: Tepati</title>
  <meta name="description" content="Sesi jastip yang sedang menerima pesanan di Tepati." />
</svelte:head>

<h1 class="text-judul font-extrabold">Sesi jastip yang menerima pesanan</h1>
<p class="mt-1 text-tinta-redup">
  Setiap jastiper punya batas dana titipan. Uang muka tercatat dan bisa diminta kembali.
</p>
<ul class="mt-5 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2 laptop:grid-cols-3">
  {#each data.sessions as session (session.id)}
    <KartuSesi {session} />
  {:else}
    <li class="rounded-kartu bg-lembar p-4 text-tinta-redup">Belum ada sesi yang dibuka.</li>
  {/each}
</ul>
