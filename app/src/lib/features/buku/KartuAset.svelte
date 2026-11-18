<script lang="ts">
  import { formatLocalDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ASSET_ACCOUNTS } from './labels';
  import type { Asset } from './types';

  interface Props {
    asset: Asset;
  }

  let { asset }: Props = $props();
</script>

<article class="flex flex-col gap-1 rounded-kartu border border-garis-tipis bg-lembar p-4">
  <h3 class="font-bold">{asset.name}</h3>
  <p class="text-kecil">
    {ASSET_ACCOUNTS[asset.account] ?? asset.account}, diperoleh {formatLocalDate(
      asset.acquired_on,
    )}, harga
    {formatRupiah(asset.cost)}, {asset.useful_months} bulan
  </p>
  <p class="text-kecil">
    Akumulasi penyusutan {formatRupiah(asset.accumulated)}, penyusutan bulan ini
    {formatRupiah(asset.monthly)}
  </p>
  <p class="font-semibold">Nilai buku {formatRupiah(asset.book_value)}</p>
  {#if asset.disposed_on}
    <p class="text-kecil text-tinta-redup">Dilepas {formatLocalDate(asset.disposed_on)}</p>
  {/if}
  <a href="/app/buku/aset/{asset.id}" class="inline-flex min-h-11 items-center font-semibold">
    Jadwal penyusutan<span class="sr-only"> {asset.name}</span>
  </a>
</article>
