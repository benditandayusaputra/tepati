<script lang="ts">
  import type { Category } from '#lib/features/usaha/types.ts';
  import Centang from '#lib/ui/Centang.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ENABLED, RADIUS_OPTIONS, categoryOptions } from './options';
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
    class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 laptop:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)]"
  >
    <Isian label="Cari penitip atau produk" name="q" type="search" value={filters.q ?? ''} />
    <Pilihan label="Jarak" name="radius" options={RADIUS_OPTIONS} value={filters.radius || '0'} />
    <Pilihan
      label="Kategori produk"
      name="kategori"
      options={categoryOptions(categories)}
      placeholder="Semua kategori"
      value={filters.kategori ?? ''}
    />
  </div>
  <div class="flex flex-wrap gap-x-6">
    <Centang name="halal" value={ENABLED} checked={filters.halal === ENABLED}
      >Punya sertifikat halal</Centang
    >
    <Centang name="izin_edar" value={ENABLED} checked={filters.izin_edar === ENABLED}
      >Punya izin edar</Centang
    >
  </div>
  <Tombol type="submit" class="self-start">Terapkan saringan</Tombol>
</form>
