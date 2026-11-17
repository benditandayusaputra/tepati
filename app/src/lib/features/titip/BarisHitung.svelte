<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Penghitung from '#lib/ui/Penghitung.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import { moneyOfLine, soldOf, type CountLine } from './count.svelte';
  import { RETURN_REASONS, optionsOf } from './labels';

  interface Props {
    line: CountLine;
  }

  let { line }: Props = $props();
  let money = $derived(moneyOfLine(line));
</script>

<li class="flex flex-col gap-3 rounded-kontrol bg-lembar p-4 shadow-lembar">
  <div class="flex flex-wrap items-baseline justify-between gap-2">
    <span class="font-bold">{line.productName}</span>
    <span class="text-kecil text-tinta-redup">Stok tercatat {line.recorded} {line.unit}</span>
  </div>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
    <Penghitung
      label="Sisa fisik {line.productName}"
      caption="Sisa"
      max={line.recorded}
      bind:value={line.remaining}
    />
    <Penghitung
      label="Dikembalikan {line.productName}"
      caption="Kembali"
      max={line.remaining}
      bind:value={line.returned}
    />
  </div>
  {#if line.storeFaultClosure}
    <p class="text-kecil font-semibold text-cap-merah">
      Barang kedaluwarsa saat toko tutup ({line.storeFaultClosure}) ditanggung toko dan tetap
      dibayar.
    </p>
  {/if}
  {#if line.returned > 0}
    <Pilihan
      label="Alasan pengembalian {line.productName}"
      name="return_reason"
      options={optionsOf(RETURN_REASONS)}
      bind:value={line.reason}
    />
  {/if}
  <p class="text-kecil" aria-live="polite">
    Terjual {soldOf(line)}, omzet {formatRupiah(money.gross)}, untung toko {formatRupiah(
      money.store,
    )}, harus setor {formatRupiah(money.consignor)}
  </p>
</li>
