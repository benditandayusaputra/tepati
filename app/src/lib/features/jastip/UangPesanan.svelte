<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import AksiUang from './AksiUang.svelte';
  import { PAYMENT_KIND, PAYMENT_METHODS, PAYMENT_STATUS } from './labels';
  import type { JastipOrder, OrderPayment } from './types';
  import { runningBalances } from './uang';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();
  const action = new ActionState();
  let method = $state('BANK_TRANSFER');
  let photos = $state<string[]>([]);
  let canPay = $derived(order.is_buyer && order.obligation > 0);
  let canRefund = $derived(!order.is_buyer && order.refund_owed > 0);
  let balances = $derived(runningBalances(order.payments));

  function stamp(): string {
    return photoStampText({
      documentNumber: order.number,
      stage: 'KIRIM',
      takenAt: new Date(),
      timezone: order.session.timezone,
    });
  }

  function record(path: string) {
    void action.run({
      method: 'POST',
      path,
      body: { method, proof_file_id: photos[0] ?? null },
      success: 'Uang tercatat. Menunggu konfirmasi.',
      onDone: () => {
        photos = [];
      },
    });
  }

  function canAnswer(payment: OrderPayment): boolean {
    if (payment.status !== 'PENDING_CONFIRMATION') return false;
    return payment.kind === 'PAYMENT' ? !order.is_buyer : order.is_buyer;
  }
</script>

<section aria-labelledby="uang-pesanan" class="flex flex-col gap-3 rounded-kartu bg-lembar p-5">
  <h2 id="uang-pesanan" class="text-judul-kartu font-bold">Buku uang pesanan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <p class="text-kecil angka">Terbayar bersih {formatRupiah(order.paid_net)}</p>
  <ul class="flex flex-col divide-y divide-garis-tipis text-kecil">
    {#each order.payments as payment, index (payment.id)}
      {@const kind = PAYMENT_KIND[payment.kind] ?? payment.kind}
      <li class="flex flex-col gap-1 py-2">
        <span class="angka">
          {kind}
          {formatRupiah(payment.amount)}, {PAYMENT_STATUS[payment.status] ?? payment.status}
        </span>
        <span class="text-tinta-redup angka">
          {formatDateTimeInZone(payment.created_at, order.session.timezone)}, {PAYMENT_METHODS[
            payment.method
          ] ?? payment.method}. Saldo {formatRupiah(balances[index] ?? 0)}
        </span>
        {#if payment.reject_reason}<span>Alasan: {payment.reject_reason}</span>{/if}
        {#if payment.proof_file_id}
          <a
            href="/api/files/{payment.proof_file_id}"
            class="inline-flex min-h-11 w-fit items-center"
            >Lihat bukti<span class="sr-only">&nbsp;{kind} {formatRupiah(payment.amount)}</span></a
          >
        {/if}
        {#if canAnswer(payment)}
          <AksiUang paymentID={payment.id} kind={payment.kind} subject={order.number} />
        {/if}
      </li>
    {/each}
  </ul>
  {#if canPay || canRefund}
    <p class="font-semibold angka">
      {canPay
        ? `Bayar ${formatRupiah(order.obligation)}`
        : `Kembalikan ${formatRupiah(order.refund_owed)}`}
    </p>
    <Pilihan
      label="Cara bayar"
      name="method"
      options={optionsOf(PAYMENT_METHODS)}
      bind:value={method}
    />
    {#if method !== 'CASH'}
      <FotoBukti label="Foto bukti transfer" bind:photos {stamp} max={1} />
    {/if}
    <Tombol
      onclick={() => record(`/jastip/orders/${order.id}/${canPay ? 'pay' : 'refunds'}`)}
      isBusy={action.isBusy}>{canPay ? 'Catat pembayaran' : 'Catat pengembalian dana'}</Tombol
    >
  {/if}
</section>
