<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import BarisPesanan from '#lib/features/jastip/BarisPesanan.svelte';
  import BatalPesanan from '#lib/features/jastip/BatalPesanan.svelte';
  import LangkahPesanan from '#lib/features/jastip/LangkahPesanan.svelte';
  import Linimasa from '#lib/features/jastip/Linimasa.svelte';
  import UangPesanan from '#lib/features/jastip/UangPesanan.svelte';
  import UlasanPesanan from '#lib/features/jastip/UlasanPesanan.svelte';
  import { CANCEL_BY, ORDER_STATUS } from '#lib/features/jastip/labels.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let order = $derived(data.order);
  let zone = $derived(order.session.timezone);
  let statusLabel = $derived(
    (order.cancel_code ? CANCEL_BY[order.cancel_code] : undefined) ??
      ORDER_STATUS[order.status] ??
      order.status,
  );
  let withheld = $derived(order.default_fee + order.default_compensation);
  const LINK = 'inline-flex min-h-11 items-center font-semibold';
</script>

<svelte:head>
  <title>Pesanan {order.number}: Tepati</title>
</svelte:head>

<div class="flex flex-col gap-6">
  <header class="flex flex-col gap-2">
    <h1 class="text-judul font-extrabold">Pesanan {order.number}</h1>
    <p class="text-tinta-redup">
      {order.session.title}, {order.is_buyer ? order.session.jastiper_name : order.buyer_name}.
    </p>
    <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
      <Chip label={statusLabel} />
      {#if order.is_buyer}
        <a href="/jastip/{order.session.code}" class={LINK}>Lihat halaman sesi</a>
      {:else}
        <a href="/app/jastip/sesi/{order.session.id}" class={LINK}>Sesi {order.session.title}</a>
      {/if}
    </div>
  </header>

  <Linimasa {order} />

  <section aria-labelledby="ringkasan" class="rounded-kartu bg-lembar p-5">
    <h2 id="ringkasan" class="text-judul-kartu font-bold">Ringkasan</h2>
    <dl class="mt-2 grid grid-cols-[minmax(0,1fr)_auto] gap-1 text-kecil">
      <dt>Perkiraan total</dt>
      <dd class="angka">{formatRupiah(order.estimate_total)}</dd>
      <dt>Paling banyak</dt>
      <dd class="angka">{formatRupiah(order.max_total)}</dd>
      <dt>Pembayaran awal</dt>
      <dd class="angka">{formatRupiah(order.upfront)}</dd>
      {#if order.bill}
        <dt>Tagihan Akhir {order.bill_number}</dt>
        <dd class="font-bold angka">{formatRupiah(order.bill.total)}</dd>
        <dt>Barang, jasa, ongkir</dt>
        <dd class="angka">
          {formatRupiah(order.bill.goods)}, {formatRupiah(order.bill.fee)}, {formatRupiah(
            order.bill.shipping,
          )}
        </dd>
      {/if}
    </dl>
    {#if order.status === 'AGREED' && order.upfront_due_at && order.obligation > 0}
      <p class="mt-2 font-semibold angka">
        Bayar {formatRupiah(order.obligation)} sebelum {formatDateTimeInZone(
          order.upfront_due_at,
          zone,
        )}
      </p>
    {/if}
    {#if order.status === 'CANCELLED' && order.ended_at}
      <p class="mt-2 text-kecil">
        {statusLabel} pada {formatDateTimeInZone(order.ended_at, zone)}.{order.cancel_note
          ? ` Alasan: ${order.cancel_note}`
          : ''}
      </p>
    {/if}
    {#if order.status === 'DEFAULTED' && order.ended_at}
      <p class="mt-2 text-kecil angka">
        Pemesan dinyatakan wanprestasi pada {formatDateTimeInZone(order.ended_at, zone)}. Jastiper
        menahan {formatRupiah(withheld)}: upah {formatRupiah(order.default_fee)}, kompensasi
        {formatRupiah(order.default_compensation)}.
      </p>
    {/if}
    {#if order.refund_owed > 0 && order.refund_due_at}
      <p class="mt-2 font-semibold angka {order.is_refund_overdue ? 'text-cap-merah' : ''}">
        Pengembalian dana {formatRupiah(order.refund_owed)}
        {order.is_refund_overdue ? 'lewat tempo' : 'paling lambat'}
        {formatDateTimeInZone(order.refund_due_at, zone)}
      </p>
    {/if}
  </section>

  <div
    class="grid grid-cols-[minmax(0,1fr)] items-start gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
  >
    <BarisPesanan {order} />
    <div class="flex flex-col gap-6">
      <UangPesanan {order} />
      <LangkahPesanan {order} />
      <UlasanPesanan {order} />
      <BatalPesanan {order} />
    </div>
  </div>
</div>
