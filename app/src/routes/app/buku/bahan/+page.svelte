<script lang="ts">
  import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
  import BelanjaBahan from '#lib/features/buku/BelanjaBahan.svelte';
  import FormBahan from '#lib/features/buku/FormBahan.svelte';
  import OpnameBahan from '#lib/features/buku/OpnameBahan.svelte';
  import { UNITS } from '#lib/features/buku/labels.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Bahan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Bahan</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Nilai bahan memakai rata-rata tertimbang bergerak. Stok bahan tidak boleh minus. Buka bahan untuk
  melihat riwayatnya.
</p>

<section aria-labelledby="daftar-bahan" class="mt-6">
  <h2 id="daftar-bahan" class="text-judul-kartu font-bold">Stok bahan</h2>
  {#if data.materials.length === 0}
    <div class="mt-3">
      <KeadaanKosong message="Belum ada bahan. Tambahkan lewat formulir di bawah." />
    </div>
  {:else}
    <ul class="mt-3 grid grid-cols-[repeat(auto-fit,minmax(16rem,1fr))] gap-2.5">
      {#each data.materials as material (material.id)}
        <li>
          <a
            href="/app/buku/bahan/{material.id}"
            class="flex min-h-11 flex-col gap-1 rounded-kontrol border border-garis-tipis bg-lembar p-3.5 no-underline"
          >
            <span class="font-bold">{material.name}</span>
            <span class="text-kecil angka">
              {formatThousands(material.qty)}
              {UNITS[material.unit] ?? material.unit}
            </span>
            <span class="text-kecil text-tinta-redup">Nilai {formatRupiah(material.value)}</span>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<div class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-3">
  <FormBahan />
  <BelanjaBahan materials={data.materials} today={data.book.today} />
  <OpnameBahan materials={data.materials} />
</div>
