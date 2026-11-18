<script lang="ts">
  import Centang from '#lib/ui/Centang.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ENABLED, HANDOVER_OPTIONS, SORT_OPTIONS, TIER_OPTIONS } from './options';
  import ParameterTetap from './ParameterTetap.svelte';

  interface Props {
    filters: Record<string, string>;
  }

  let { filters }: Props = $props();
</script>

<form method="GET" class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5">
  <ParameterTetap />
  <div
    class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 laptop:grid-cols-[minmax(0,2fr)_repeat(4,minmax(0,1fr))]"
  >
    <Isian
      label="Cari barang, kota, atau jastiper"
      name="q"
      type="search"
      value={filters.q ?? ''}
    />
    <Pilihan
      label="Serah terima"
      name="handover"
      options={HANDOVER_OPTIONS}
      value={filters.handover ?? ''}
    />
    <Pilihan
      label="Tingkat jastiper"
      name="min_tier"
      options={TIER_OPTIONS}
      value={filters.min_tier ?? ''}
    />
    <Isian
      label="Tiba paling lambat"
      name="arrive_by"
      type="date"
      value={filters.arrive_by ?? ''}
    />
    <Pilihan
      label="Urutkan"
      name="sort"
      options={SORT_OPTIONS}
      value={filters.sort || 'deadline'}
    />
  </div>
  <Centang name="deposit" value={ENABLED} checked={filters.deposit === ENABLED}
    >Bisa bayar DP</Centang
  >
  <Tombol type="submit" class="self-start">Terapkan saringan</Tombol>
</form>
