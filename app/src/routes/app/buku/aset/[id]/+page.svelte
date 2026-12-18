<script lang="ts">
  import { formatLocalDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import DialogLepasAset from '#lib/features/buku/DialogLepasAset.svelte';
  import { ASSET_ACCOUNTS, DEPRECIATION_METHODS } from '#lib/features/buku/labels.ts';
  import { MONTHS_PAGE_SIZE, SCHEDULE_COLUMNS, scheduleRows } from '#lib/features/buku/riwayat.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let asset = $derived(data.schedule.asset);
  let isDisposing = $state(false);
  let message = $state('');
</script>

<svelte:head>
  <title>{asset.name}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">{asset.name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  {ASSET_ACCOUNTS[asset.account] ?? asset.account}, diperoleh {formatLocalDate(asset.acquired_on)},
  {asset.useful_months} bulan, {DEPRECIATION_METHODS[asset.method] ?? asset.method}
</p>
<p role="status" class="mt-3 font-semibold">{message}</p>
<dl class="mt-3 grid grid-cols-2 gap-2.5 tablet:grid-cols-4 laptop:grid-cols-2 desktop:grid-cols-4">
  <KartuKpi label="Harga perolehan" value={formatRupiah(asset.cost)} />
  <KartuKpi label="Akumulasi penyusutan" value={formatRupiah(asset.accumulated)} />
  <KartuKpi label="Nilai buku" value={formatRupiah(asset.book_value)} />
  <KartuKpi label="Penyusutan bulan ini" value={formatRupiah(asset.monthly)} />
</dl>

{#if asset.disposed_on}
  <p class="mt-4 rounded-kontrol bg-lembar p-4">
    Dilepas {formatLocalDate(asset.disposed_on)} dengan hasil {formatRupiah(
      asset.disposal_proceeds ?? 0,
    )}.
  </p>
{:else}
  <div class="mt-4">
    <Tombol variant="garis" onclick={() => (isDisposing = true)}>Lepas aset</Tombol>
  </div>
  <DialogLepasAset
    {asset}
    today={data.book.today}
    bind:isOpen={isDisposing}
    onDone={(text) => (message = text)}
  />
{/if}

<section
  aria-labelledby="jadwal"
  class="mt-6 rounded-kartu border border-garis-tipis bg-lembar p-5"
>
  <h2 id="jadwal" class="text-judul-kartu font-bold">Jadwal penyusutan</h2>
  <div class="mt-3">
    {#if data.schedule.rows.length === 0}
      <KeadaanKosong message="Tanah tidak disusutkan." />
    {:else}
      <Tabel
        caption="Jadwal penyusutan {asset.name}"
        columns={SCHEDULE_COLUMNS}
        rows={scheduleRows(data.schedule.rows)}
        pageSize={MONTHS_PAGE_SIZE}
      />
    {/if}
  </div>
</section>
