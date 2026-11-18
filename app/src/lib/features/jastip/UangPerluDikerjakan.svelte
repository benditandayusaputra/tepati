<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import AksiUang from './AksiUang.svelte';
  import { PAYMENT_METHODS } from './labels';
  import type { JastipMoney } from './types';
  import { pendingPayments } from './uang';

  interface Props {
    money: JastipMoney;
    timezone: string;
  }

  let { money, timezone }: Props = $props();
  let pending = $derived(pendingPayments(money));
  const CARD = 'flex flex-col gap-2 rounded-kontrol border border-garis-tipis p-3.5';
</script>

<section aria-labelledby="perlu-dikerjakan" class="flex flex-col gap-3">
  <h2 id="perlu-dikerjakan" class="text-judul-kartu font-bold">Perlu dikerjakan</h2>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-2">
    <section
      aria-labelledby="uang-menunggu"
      class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
    >
      <h3 id="uang-menunggu" class="font-bold">Pembayaran menunggu konfirmasi</h3>
      {#if pending.length === 0}
        <KeadaanKosong icon="dompet" message="Tidak ada pembayaran yang menunggu." />
      {:else}
        <ul class="flex flex-col gap-3">
          {#each pending as payment (payment.id)}
            <li class={CARD}>
              <p class="font-semibold angka">{payment.order_number}, {payment.buyer_name}</p>
              <p class="text-kecil angka">
                {formatRupiah(payment.amount)}, {PAYMENT_METHODS[payment.method] ?? payment.method},
                {formatDateTimeInZone(payment.created_at, timezone)}
              </p>
              {#if payment.proof_file_id}
                <a
                  href="/api/files/{payment.proof_file_id}"
                  class="inline-flex min-h-11 w-fit items-center"
                  >Lihat bukti<span class="sr-only">&nbsp;{payment.order_number}</span></a
                >
              {/if}
              <AksiUang paymentID={payment.id} kind="PAYMENT" subject={payment.order_number} />
            </li>
          {/each}
        </ul>
      {/if}
    </section>
    <section
      aria-labelledby="wajib-kembali"
      class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
    >
      <h3 id="wajib-kembali" class="font-bold">Wajib dikembalikan</h3>
      {#if money.refunds_owed.length === 0}
        <KeadaanKosong icon="dompet" message="Tidak ada pengembalian dana yang harus dibayar." />
      {:else}
        <ul class="flex flex-col gap-3">
          {#each money.refunds_owed as refund (refund.order_id)}
            <li class={CARD}>
              <a
                href="/app/jastip/pesanan/{refund.order_id}"
                class="inline-flex min-h-11 w-fit items-center font-bold angka">{refund.number}</a
              >
              <p class="text-kecil">{refund.buyer_name}</p>
              <p class="font-semibold angka">{formatRupiah(refund.amount)}</p>
              {#if refund.is_overdue}
                <Chip label="Lewat tempo" tone="bahaya" />
              {:else if refund.due_at}
                <p class="text-kecil">
                  Paling lambat {formatDateTimeInZone(refund.due_at, timezone)}
                </p>
              {/if}
              <Tombol variant="garis" class="w-fit" href="/app/jastip/pesanan/{refund.order_id}"
                >Catat pengembalian<span class="sr-only">&nbsp;{refund.number}</span></Tombol
              >
            </li>
          {/each}
        </ul>
      {/if}
    </section>
  </div>
</section>
