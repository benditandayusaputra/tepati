<script lang="ts">
  import type { ChartPoint, DonutSlice } from '#lib/domain/grafik.ts';
  import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
  import GrafikBatang from '#lib/ui/GrafikBatang.svelte';
  import GrafikDonat from '#lib/ui/GrafikDonat.svelte';
  import GrafikKolom from '#lib/ui/GrafikKolom.svelte';

  const FIRST_DAY = 4;
  const DAILY_GROSS = [
    42000, 56000, 0, 38000, 71000, 64000, 90000, 48000, 52000, 0, 61000, 83000, 77000, 95000,
  ];
  const dailyPoints: ChartPoint[] = DAILY_GROSS.map((value, index) => {
    const day = FIRST_DAY + index;
    return {
      key: `hari-${day}`,
      label: `${day} Nov`,
      tick: `${day}`,
      value,
      valueLabel: formatRupiah(value),
    };
  });

  const STORE_PROFIT = 186000;
  const CONSIGNOR_SHARE = 1054000;
  const shareSlices: DonutSlice[] = [
    {
      key: 'toko',
      label: 'Untung toko',
      value: STORE_PROFIT,
      valueLabel: formatRupiah(STORE_PROFIT),
      tone: 'karbon',
    },
    {
      key: 'penitip',
      label: 'Hak penitip',
      value: CONSIGNOR_SHARE,
      valueLabel: formatRupiah(CONSIGNOR_SHARE),
      tone: 'kuning',
    },
  ];

  const TOP_PRODUCTS: [string, number, number, string?][] = [
    ['Roti Manis', 240000, 120, '#grafik'],
    ['Keripik Tempe', 195000, 65, '#grafik'],
    ['Kue Bolu Pandan', 160000, 40],
    ['Rempeyek Kacang', 96000, 48],
    ['Onde-onde', 54000, 36],
  ];
  const productPoints: ChartPoint[] = TOP_PRODUCTS.map(([name, gross, sold, href]) => ({
    key: name,
    label: name,
    tick: name,
    value: gross,
    valueLabel: formatRupiah(gross),
    detail: `${formatThousands(sold)} unit terjual`,
    href,
  }));
</script>

<section id="grafik" aria-labelledby="judul-grafik" class="flex flex-col gap-3">
  <h2 id="judul-grafik" class="text-judul-kartu font-bold">Grafik</h2>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-4 laptop:grid-cols-2">
    <div class="laptop:col-span-2">
      <GrafikKolom
        title="Omzet harian contoh"
        points={dailyPoints}
        formatValue={formatRupiah}
        labelHeader="Tanggal"
        valueHeader="Omzet"
        emptyMessage="Belum ada penjualan pada rentang ini."
        headingLevel={3}
      />
    </div>
    <GrafikDonat
      title="Pembagian omzet contoh"
      slices={shareSlices}
      totalLabel="Omzet"
      totalValue={formatRupiah(STORE_PROFIT + CONSIGNOR_SHARE)}
      labelHeader="Pihak"
      valueHeader="Jumlah"
      emptyMessage="Belum ada omzet untuk dibagi."
      headingLevel={3}
    />
    <GrafikBatang
      title="Produk terlaris contoh"
      points={productPoints}
      labelHeader="Produk"
      valueHeader="Omzet"
      emptyMessage="Belum ada produk terjual."
      headingLevel={3}
    />
  </div>
</section>
