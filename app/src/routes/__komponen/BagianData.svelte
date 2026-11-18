<script lang="ts">
  import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
  import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Kerangka from '#lib/ui/Kerangka.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  const DEMO_PAGE_SIZE = 5;
  const DEMO_COLUMNS: TableColumn[] = [
    { key: 'mitra', label: 'Mitra' },
    { key: 'terjual', label: 'Terjual', isNumeric: true },
    { key: 'omzet', label: 'Omzet', isNumeric: true },
    { key: 'hak', label: 'Hak penitip', isNumeric: true },
  ];
  const DEMO_ROWS: [string, number, number, number][] = [
    ['Warung Bu Sri', 120, 240000, 210000],
    ['Toko Pak Dedi', 86, 172000, 150500],
    ['Kios Mbak Rina', 64, 128000, 112000],
    ['Kantin Sekolah Harapan', 150, 300000, 262500],
    ['Warung Kopi Pak Made', 42, 84000, 73500],
    ['Toko Kue Bu Lilis', 38, 95000, 83125],
    ['Koperasi Karyawan Sejahtera', 210, 420000, 367500],
    ['Kios Pasar Badung', 27, 54000, 47250],
    ['Warung Mbok Darmi', 55, 110000, 96250],
    ['Toko Oleh-oleh Bali Asri', 98, 245000, 214375],
    ['Kedai Teh Nusantara', 19, 38000, 33250],
    ['Minimarket Gang Mawar', 73, 146000, 127750],
  ];
  const demoRows: TableRow[] = DEMO_ROWS.map(([partner, sold, gross, share]) => ({
    key: partner,
    cells: {
      mitra: partner,
      terjual: `${formatThousands(sold)} unit`,
      omzet: formatRupiah(gross),
      hak: formatRupiah(share),
    },
    sortValues: { terjual: sold, omzet: gross, hak: share },
  }));
  const REPORT_TABS = [
    { key: 'penjualan', label: 'Penjualan' },
    { key: 'setoran', label: 'Setoran' },
  ];
  const REPORT_TEXT: Record<string, string> = {
    penjualan: 'Penjualan 30 hari terakhir dikelompokkan per mitra dan per produk.',
    setoran: 'Setoran yang belum lunas diurutkan dari jatuh tempo terdekat.',
  };
</script>

<section aria-labelledby="kartu-angka" class="flex flex-col gap-3">
  <h2 id="kartu-angka" class="text-judul-kartu font-bold">Kartu angka</h2>
  <dl class="grid grid-cols-2 gap-2.5 desktop:grid-cols-4">
    <KartuKpi label="Omzet 30 hari" value="Rp1.240.000" caption="620 unit terjual" />
    <KartuKpi
      label="Harus setor"
      value="Rp412.500"
      caption="Rp262.500 jatuh tempo dalam 3 hari"
      tone="peringatan"
    />
    <KartuKpi label="Setoran lewat tempo" value="Rp150.000" caption="1 Setoran" tone="bahaya" />
    <KartuKpi label="Unit titipan" value="120" />
  </dl>
</section>

<section aria-labelledby="tabel" class="flex flex-col gap-3">
  <h2 id="tabel" class="text-judul-kartu font-bold">Tabel</h2>
  <Tabel
    caption="Penjualan per mitra"
    columns={DEMO_COLUMNS}
    rows={demoRows}
    pageSize={DEMO_PAGE_SIZE}
    isSearchable
    searchLabel="Cari mitra"
    initialSort={{ key: 'omzet', direction: 'descending' }}
  />
</section>

<section aria-labelledby="tab" class="flex flex-col gap-3">
  <h2 id="tab" class="text-judul-kartu font-bold">Tab</h2>
  <div class="flex flex-col items-start">
    <TabPilihan label="Jenis laporan" tabs={REPORT_TABS}>
      {#snippet panel(key: string)}
        <p>{REPORT_TEXT[key]}</p>
      {/snippet}
    </TabPilihan>
  </div>
</section>

<section aria-labelledby="kosong" class="flex flex-col gap-3">
  <h2 id="kosong" class="text-judul-kartu font-bold">Keadaan kosong</h2>
  <KeadaanKosong illustration="IL-06" message="Belum ada penjualan 30 hari terakhir.">
    <Tombol href="/app/catat">Catat Hitung Sisa</Tombol>
  </KeadaanKosong>
</section>

<section aria-labelledby="kerangka" class="flex flex-col gap-3">
  <h2 id="kerangka" class="text-judul-kartu font-bold">Kerangka muat</h2>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-4 laptop:grid-cols-3">
    <Kerangka shape="kpi" label="Memuat angka" />
    <Kerangka shape="grafik" label="Memuat grafik" />
    <Kerangka shape="baris" label="Memuat daftar" />
  </div>
</section>
