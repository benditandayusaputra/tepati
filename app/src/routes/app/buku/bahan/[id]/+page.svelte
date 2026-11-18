<script lang="ts">
  import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
  import { UNITS } from '#lib/features/buku/labels.ts';
  import {
    MOVEMENT_COLUMNS,
    MOVEMENTS_PAGE_SIZE,
    movementRows,
  } from '#lib/features/buku/riwayat.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let material = $derived(data.movements.material);
  let unit = $derived(UNITS[material.unit] ?? material.unit);
</script>

<svelte:head>
  <title>{material.name}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">{material.name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Riwayat dicatat sejak fitur ini aktif. Stok sebelumnya tampil sebagai saldo awal.
</p>
<dl class="mt-4 grid grid-cols-2 gap-2.5">
  <KartuKpi label="Stok" value="{formatThousands(material.qty)} {unit}" />
  <KartuKpi label="Nilai" value={formatRupiah(material.value)} />
</dl>
<section
  aria-labelledby="riwayat-bahan"
  class="mt-6 rounded-kartu border border-garis-tipis bg-lembar p-5"
>
  <h2 id="riwayat-bahan" class="text-judul-kartu font-bold">Riwayat {material.name}</h2>
  <div class="mt-3">
    <Tabel
      caption="Riwayat {material.name}"
      columns={MOVEMENT_COLUMNS}
      rows={movementRows(data.movements.rows, unit)}
      pageSize={MOVEMENTS_PAGE_SIZE}
      emptyMessage="Belum ada mutasi bahan ini."
    />
  </div>
</section>
