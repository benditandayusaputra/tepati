<script lang="ts">
  import BagianUmur from '#lib/features/buku/BagianUmur.svelte';
  import { agingWorkbook } from '#lib/features/buku/ekspor-laporan.ts';
  import { agingSentence, bucketLabels } from '#lib/features/buku/umur.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TombolExcel from '#lib/ui/TombolExcel.svelte';
  import type { PageProps } from './$types';

  const TABS = [
    { key: 'piutang', label: 'Piutang' },
    { key: 'utang', label: 'Utang' },
  ];
  const EMPTY: Record<string, string> = {
    piutang: 'Tidak ada piutang terbuka per tanggal ini.',
    utang: 'Tidak ada utang terbuka per tanggal ini.',
  };

  let { data }: PageProps = $props();
  let aging = $derived(data.aging);
  let labels = $derived(bucketLabels(aging.bucket_days));
  let meta = $derived({
    businessName: data.book.name,
    period: { from: aging.as_of, to: aging.as_of },
    today: data.book.today,
  });
</script>

<svelte:head>
  <title>Umur piutang dan utang: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Umur piutang dan utang</h1>
  <TombolExcel
    fileName="umur-piutang-utang-{aging.as_of}.xlsx"
    build={() => agingWorkbook(aging, meta)}
  />
</div>
<p class="mt-1 max-w-[60ch] text-tinta-redup">{agingSentence(aging)}</p>
<form method="GET" class="mt-4 flex flex-wrap items-end gap-3">
  <Isian label="Per tanggal" name="per" type="date" value={aging.as_of} />
  <Tombol type="submit" variant="garis">Tampilkan</Tombol>
</form>

<div class="mt-6">
  <TabPilihan label="Jenis" tabs={TABS}>
    {#snippet panel(selected)}
      {@const accounts = selected === 'utang' ? aging.payables : aging.receivables}
      <div class="flex flex-col gap-6">
        {#each accounts as account (account.code)}
          <BagianUmur {account} {labels} />
        {:else}
          <KeadaanKosong message={EMPTY[selected] ?? ''} />
        {/each}
      </div>
    {/snippet}
  </TabPilihan>
</div>
