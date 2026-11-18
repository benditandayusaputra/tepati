<script lang="ts">
  import BarisLaporan from './BarisLaporan.svelte';
  import type { Statements } from './types';

  interface Props {
    position: Statements['position'];
  }

  let { position }: Props = $props();
  let isBalanced = $derived(position.total_assets === position.total_liabilities_equity);
</script>

<section
  aria-labelledby="posisi-keuangan"
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
>
  <h2 id="posisi-keuangan" class="text-judul-kartu font-bold">Laporan Posisi Keuangan</h2>
  <BarisLaporan
    rows={[...position.current_assets, ...position.fixed_assets]}
    total={{ label: 'Jumlah aset', amount: position.total_assets }}
  />
  <BarisLaporan
    rows={[...position.liabilities, ...position.equity]}
    total={{ label: 'Jumlah liabilitas dan ekuitas', amount: position.total_liabilities_equity }}
  />
  <p class="text-kecil font-semibold {isBalanced ? 'text-cap-hijau' : 'text-cap-merah'}">
    {isBalanced
      ? 'Seimbang: aset sama dengan liabilitas ditambah ekuitas.'
      : 'Posisi keuangan tidak seimbang.'}
  </p>
</section>
