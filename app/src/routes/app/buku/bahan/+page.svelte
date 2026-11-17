<script lang="ts">
  import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
  import BelanjaBahan from '#lib/features/buku/BelanjaBahan.svelte';
  import FormBahan from '#lib/features/buku/FormBahan.svelte';
  import OpnameBahan from '#lib/features/buku/OpnameBahan.svelte';
  import { UNITS } from '#lib/features/buku/labels.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Bahan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Bahan</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Nilai bahan memakai rata-rata tertimbang bergerak. Stok bahan tidak boleh minus.
</p>

<section aria-labelledby="daftar-bahan" class="mt-6 rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="daftar-bahan" class="text-judul-kartu font-bold">Stok bahan</h2>
  <ul class="mt-2 flex flex-col gap-1 text-kecil">
    {#each data.materials as material (material.id)}
      <li class="flex justify-between gap-3">
        <span>{material.name}</span>
        <span class="font-mono">
          {formatThousands(material.qty)}
          {UNITS[material.unit] ?? material.unit}, {formatRupiah(material.value)}
        </span>
      </li>
    {:else}
      <li class="text-tinta-redup">Belum ada bahan.</li>
    {/each}
  </ul>
</section>

<div class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-3">
  <FormBahan />
  <BelanjaBahan materials={data.materials} today={data.book.today} />
  <OpnameBahan materials={data.materials} />
</div>
