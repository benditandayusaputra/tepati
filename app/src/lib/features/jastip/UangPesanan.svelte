<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { PAYMENT_METHODS, PAYMENT_STATUS } from './labels';
  import type { JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();
  const action = new ActionState();
  let method = $state('BANK_TRANSFER');
  let photos = $state<string[]>([]);
  let canPay = $derived(order.is_buyer && order.obligation > 0);
  let canRefund = $derived(!order.is_buyer && order.refund_owed > 0);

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
      onDone: () => {
        photos = [];
      },
    });
  }

  function confirm(paymentID: string, isRefund: boolean) {
    void action.run({
      method: 'POST',
      path: `/jastip/${isRefund ? 'refunds' : 'payments'}/${paymentID}/confirm`,
    });
  }
</script>

<section
  aria-labelledby="uang-pesanan"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="uang-pesanan" class="text-judul-kartu font-bold">Buku uang pesanan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <p class="text-kecil">Terbayar bersih {formatRupiah(order.paid_net)}</p>
  <ul class="flex flex-col gap-2 text-kecil">
    {#each order.payments as payment (payment.id)}
      <li class="flex flex-wrap items-center justify-between gap-2">
        <span>
          {payment.kind === 'REFUND' ? 'Pengembalian' : 'Pembayaran'}
          {formatRupiah(payment.amount)}, {PAYMENT_STATUS[payment.status] ?? payment.status}
        </span>
        {#if payment.status === 'PENDING_CONFIRMATION' && payment.kind === 'PAYMENT' && !order.is_buyer}
          <Tombol onclick={() => confirm(payment.id, false)}>Uang diterima</Tombol>
        {:else if payment.status === 'PENDING_CONFIRMATION' && payment.kind === 'REFUND' && order.is_buyer}
          <Tombol onclick={() => confirm(payment.id, true)}>Uang kembali diterima</Tombol>
        {/if}
      </li>
    {/each}
  </ul>
  {#if canPay || canRefund}
    <p class="font-semibold">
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
