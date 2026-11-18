<script lang="ts">
  import type { Category } from '#lib/features/usaha/types.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { MODEL_OPTIONS, RADIUS_OPTIONS, STORE_KIND_OPTIONS, categoryOptions } from './options';
  import ParameterTetap from './ParameterTetap.svelte';

  interface Props {
    filters: Record<string, string>;
    categories: Category[];
  }

  let { filters, categories }: Props = $props();
</script>

<form method="GET" class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5">
  <ParameterTetap />
  <div
    class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 laptop:grid-cols-[minmax(0,2fr)_repeat(4,minmax(0,1fr))]"
  >
    <Isian label="Cari nama toko" name="q" type="search" value={filters.q ?? ''} />
    <Pilihan label="Jarak" name="radius" options={RADIUS_OPTIONS} value={filters.radius || '0'} />
    <Pilihan
      label="Jenis toko"
      name="jenis"
      options={STORE_KIND_OPTIONS}
      placeholder="Semua jenis"
      value={filters.jenis ?? ''}
    />
    <Pilihan
      label="Kategori diterima"
      name="kategori"
      options={categoryOptions(categories)}
      placeholder="Semua kategori"
      value={filters.kategori ?? ''}
    />
    <Pilihan
      label="Model titip"
      name="model"
      options={MODEL_OPTIONS}
      placeholder="Semua model"
      value={filters.model ?? ''}
    />
  </div>
  <Tombol type="submit" class="self-start">Terapkan saringan</Tombol>
</form>
