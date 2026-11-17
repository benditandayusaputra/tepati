<script lang="ts">
  import KartuJurnal from '#lib/features/buku/KartuJurnal.svelte';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Jurnal Umum: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Jurnal Umum</h1>
  <Tombol variant="garis" href="/app/buku/jurnal/baru">Jurnal manual</Tombol>
</div>
<PilihPeriode period={data.period} />

<div class="mt-6 flex flex-col gap-3">
  {#each data.entries as entry (entry.id)}
    <KartuJurnal {entry} />
  {:else}
    <p class="rounded-kontrol bg-lembar p-4 text-kecil text-tinta-redup">
      Belum ada jurnal pada periode ini.
    </p>
  {/each}
</div>
