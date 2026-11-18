<script lang="ts">
  import SaringanSesi from '#lib/features/jastip/SaringanSesi.svelte';
  import KartuSesi from '#lib/features/publik/KartuSesi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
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
<div class="mt-5 flex flex-col gap-4">
  <SaringanSesi filters={data.filters} />
  <p role="status" class="text-kecil font-semibold angka">{data.sessions.length} sesi cocok</p>
  {#if data.sessions.length === 0}
    <KeadaanKosong illustration="IL-09" message="Belum ada sesi yang cocok dengan saringan.">
      <Tombol variant="garis" href="/jastip">Hapus saringan</Tombol>
    </KeadaanKosong>
  {:else}
    <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2 laptop:grid-cols-3">
      {#each data.sessions as session (session.id)}
        <KartuSesi {session} />
      {/each}
    </ul>
  {/if}
</div>
