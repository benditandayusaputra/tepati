<script lang="ts">
  import BarisLaporan from './BarisLaporan.svelte';
  import type { Statements } from './types';

  interface Props {
    income: Statements['income'];
  }

  let { income }: Props = $props();
</script>

<section
  aria-labelledby="laba-rugi"
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
>
  <h2 id="laba-rugi" class="text-judul-kartu font-bold">Laporan Laba Rugi</h2>
  <BarisLaporan
    rows={income.revenue}
    total={{ label: 'Jumlah pendapatan usaha', amount: income.total_revenue }}
  />
  <BarisLaporan
    rows={[{ code: '5101', name: 'Harga pokok penjualan', amount: income.cogs }]}
    total={{ label: 'Laba kotor', amount: income.gross_profit }}
  />
  <BarisLaporan
    rows={income.expenses}
    total={{ label: 'Laba usaha', amount: income.operating_profit }}
  />
  <BarisLaporan
    rows={income.other}
    total={{ label: 'Laba sebelum pajak', amount: income.profit_before_tax }}
  />
  <BarisLaporan
    rows={[{ code: '8101', name: 'Beban pajak penghasilan', amount: income.tax }]}
    total={{ label: 'Laba bersih', amount: income.net_profit }}
  />
</section>
