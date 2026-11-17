<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import BarisPesanan from '#lib/features/jastip/BarisPesanan.svelte';
  import LangkahPesanan from '#lib/features/jastip/LangkahPesanan.svelte';
  import UangPesanan from '#lib/features/jastip/UangPesanan.svelte';
  import { ORDER_STATUS } from '#lib/features/jastip/labels.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let order = $derived(data.order);
</script>

<svelte:head>
  <title>Pesanan {order.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Pesanan {order.number}</h1>
<p class="mt-1 text-tinta-redup">
  {order.session.title}, {order.is_buyer ? order.session.jastiper_name : order.buyer_name}.
  <span class="font-semibold">{ORDER_STATUS[order.status] ?? order.status}</span>
</p>

<section aria-labelledby="ringkasan" class="mt-6 rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="ringkasan" class="text-judul-kartu font-bold">Ringkasan</h2>
  <dl class="mt-2 grid grid-cols-[minmax(0,1fr)_auto] gap-1 text-kecil">
    <dt>Perkiraan total</dt>
    <dd class="font-mono">{formatRupiah(order.estimate_total)}</dd>
    <dt>Paling banyak</dt>
    <dd class="font-mono">{formatRupiah(order.max_total)}</dd>
    <dt>Pembayaran awal</dt>
    <dd class="font-mono">{formatRupiah(order.upfront)}</dd>
    {#if order.bill}
      <dt>Tagihan Akhir {order.bill_number}</dt>
      <dd class="font-mono font-bold">{formatRupiah(order.bill.total)}</dd>
      <dt>Barang, jasa, ongkir</dt>
      <dd class="font-mono">
        {formatRupiah(order.bill.goods)}, {formatRupiah(order.bill.fee)}, {formatRupiah(
          order.bill.shipping,
        )}
      </dd>
    {/if}
  </dl>
  {#if order.refund_owed > 0 && order.refund_due_at}
    <p class="mt-2 font-semibold {order.is_refund_overdue ? 'text-cap-merah' : ''}">
      Pengembalian dana {formatRupiah(order.refund_owed)}
      {order.is_refund_overdue ? 'lewat tempo' : 'paling lambat'}
      {formatDateTimeInZone(order.refund_due_at, order.session.timezone)}
    </p>
  {/if}
</section>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <BarisPesanan {order} />
  <div class="flex flex-col gap-6">
    <UangPesanan {order} />
    <LangkahPesanan {order} />
  </div>
</div>
