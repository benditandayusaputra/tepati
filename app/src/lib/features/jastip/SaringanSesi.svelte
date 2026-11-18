<script lang="ts">
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Centang from '#lib/ui/Centang.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { HANDOVER_FILTERS, SEARCH_SORTS, TIER_FILTERS } from './labels';

  interface Props {
    filters: Record<string, string>;
  }

  let { filters }: Props = $props();
  const DEPOSIT_ON = '1';
</script>

<form
  method="GET"
  action="/jastip"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2">
    <Pilihan
      label="Serah terima"
      name="handover"
      options={optionsOf(HANDOVER_FILTERS)}
      value={filters.handover ?? ''}
    />
    <Pilihan
      label="Tingkat jastiper"
      name="min_tier"
      options={optionsOf(TIER_FILTERS)}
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
      options={optionsOf(SEARCH_SORTS)}
      value={filters.sort ?? 'deadline'}
    />
  </div>
  <Centang name="deposit" value={DEPOSIT_ON} checked={filters.deposit === DEPOSIT_ON}
    >Bisa bayar DP</Centang
  >
  <div class="flex flex-wrap gap-3">
    <Tombol type="submit">Terapkan saringan</Tombol>
    <Tombol variant="garis" href="/jastip">Hapus saringan</Tombol>
  </div>
</form>
