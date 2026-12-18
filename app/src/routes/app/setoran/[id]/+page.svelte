<script lang="ts">
  import { formatDate, formatLocalDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import SetoranTerkait from '#lib/features/sanggahan/SetoranTerkait.svelte';
  import TolakSetoran from '#lib/features/sanggahan/TolakSetoran.svelte';
  import DaftarPembayaran from '#lib/features/titip/DaftarPembayaran.svelte';
  import { MODEL_LABELS, SETTLEMENT_STATUS, stampOf } from '#lib/features/titip/labels.ts';
  import PanelBayar from '#lib/features/titip/PanelBayar.svelte';
  import Cap from '#lib/ui/Cap.svelte';
  import LembarNota from '#lib/ui/LembarNota.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let settlement = $derived(data.settlement);
  let mark = $derived(stampOf(settlement.status));
  let dueDate = $derived(formatLocalDate(settlement.due_date));
  let whatsappText = $derived(
    encodeURIComponent(
      `Halo, Setoran ${settlement.number} sebesar ${formatRupiah(settlement.remaining)} jatuh tempo ${dueDate}. Terima kasih.`,
    ),
  );
</script>

<svelte:head>
  <title>Setoran {settlement.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">
  Setoran {settlement.store_name} ke {settlement.consignor_name}
</h1>
<p class="mt-1 text-tinta-redup">
  {SETTLEMENT_STATUS[settlement.status]}, jatuh tempo {dueDate}{settlement.is_overdue
    ? ', lewat jatuh tempo'
    : ''}
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <div class="flex flex-col gap-6">
    <LembarNota
      number={settlement.number}
      date={formatDate(settlement.issued_at)}
      label="Lembar Setoran"
    >
      {#snippet stamp()}
        {#if mark}<Cap
            text={mark.text}
            label="Status {SETTLEMENT_STATUS[settlement.status]}"
            color={mark.color}
            motion="jatuh"
          />{/if}
      {/snippet}
      <table class="w-full text-[14px]">
        <caption class="sr-only">Rincian Setoran</caption>
        <thead>
          <tr class="text-left text-[13px] text-tinta-redup">
            <th scope="col" class="py-1 font-semibold">Produk</th>
            <th scope="col" class="py-1 pl-3 text-right font-semibold">Jumlah</th>
            <th scope="col" class="hidden py-1 pl-3 text-right font-semibold hp:table-cell"
              >Omzet</th
            >
            <th scope="col" class="py-1 pl-3 text-right font-semibold">Hak penitip</th>
          </tr>
        </thead>
        <tbody>
          {#each settlement.lines as line (line.product_name + line.retail_price)}
            <tr>
              <td class="py-1"
                >{line.product_name}
                <span class="block text-[12px] text-tinta-redup"
                  >{MODEL_LABELS[line.pricing_model]}, {formatRupiah(line.retail_price)}<span
                    class="hp:hidden">, omzet {formatRupiah(line.gross_amount)}</span
                  ></span
                ></td
              >
              <td class="py-1 pl-3 text-right">{line.qty}</td>
              <td class="hidden py-1 pl-3 text-right hp:table-cell"
                >{formatRupiah(line.gross_amount)}</td
              >
              <td class="py-1 pl-3 text-right">{formatRupiah(line.consignor_amount)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
      <div class="mt-3 flex flex-col gap-1 border-t-[1.5px] border-dashed border-garis-tipis pt-3">
        <p class="flex justify-between">
          <span>Untung toko</span><span>{formatRupiah(settlement.store_amount)}</span>
        </p>
        {#if settlement.credit_applied > 0}<p class="flex justify-between">
            <span>Potongan saldo kredit</span><span>-{formatRupiah(settlement.credit_applied)}</span
            >
          </p>{/if}
        <p class="flex justify-between font-semibold">
          <span>Jumlah tagihan</span><span>{formatRupiah(settlement.amount_due)}</span>
        </p>
        <p class="flex justify-between">
          <span>Terbayar</span><span>{formatRupiah(settlement.paid_total)}</span>
        </p>
        <p class="flex justify-between font-semibold">
          <span>Sisa</span><span>{formatRupiah(settlement.remaining)}</span>
        </p>
      </div>
    </LembarNota>
    {#if settlement.counts.length > 0}
      <p class="text-kecil">
        Dari Hitung Sisa
        {#each settlement.counts as count, index (count.id)}{index > 0 ? ', ' : ' '}<a
            href="/app/hitung/{count.id}"
            class="font-mono">{count.number}</a
          >{/each}
      </p>
    {/if}
  </div>
  <div class="flex flex-col gap-6">
    <PanelBayar {settlement} />
    <DaftarPembayaran {settlement} />
    <SetoranTerkait {settlement} />
    {#if settlement.can_dispute}<TolakSetoran {settlement} />{/if}
    {#if settlement.my_side === 'CONSIGNOR' && settlement.remaining > 0}
      <a href="https://wa.me/?text={whatsappText}" class="text-kecil">Ingatkan lewat WhatsApp</a>
    {/if}
  </div>
</div>
