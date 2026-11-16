<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ActionState } from './action.svelte';
  import { PAYMENT_METHODS, PAYMENT_REJECTION_REASONS, PAYMENT_STATUS, optionsOf } from './labels';
  import type { SettlementDetail } from './records';

  interface Props {
    settlement: SettlementDetail;
  }

  let { settlement }: Props = $props();
  const action = new ActionState();
  let rejecting = $state<string | null>(null);
  let reason = $state('NOT_RECEIVED');
  let isConsignor = $derived(settlement.my_side === 'CONSIGNOR');

  function confirm(paymentID: string) {
    void action.run({
      method: 'POST',
      path: `/payments/${paymentID}/confirm`,
      success: 'Pembayaran diterima.',
    });
  }

  function reject(paymentID: string) {
    void action.run({
      method: 'POST',
      path: `/payments/${paymentID}/reject`,
      body: { reason, note: '' },
      success: 'Pembayaran ditolak.',
    });
    rejecting = null;
  }
</script>

<section
  aria-labelledby="riwayat-bayar"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="riwayat-bayar" class="text-judul-kartu font-bold">Riwayat pembayaran</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#each settlement.payments as payment (payment.id)}
    <article class="flex flex-col gap-2 rounded-kontrol border-[1.5px] border-garis-tipis p-3">
      <p class="font-semibold">{formatRupiah(payment.amount)}, {PAYMENT_METHODS[payment.method]}</p>
      <p class="text-kecil text-tinta-redup">
        {PAYMENT_STATUS[payment.status]}{payment.confirm_method === 'AUTO'
          ? ' karena tidak ditanggapi 72 jam'
          : ''}, dicatat {formatDateTimeInZone(payment.created_at, settlement.store_timezone)}
      </p>
      {#if payment.proof_file_id}
        <a href="/api/files/{payment.proof_file_id}" class="text-kecil">Lihat bukti bayar</a>
      {/if}
      {#if isConsignor && payment.status === 'PENDING_CONFIRMATION'}
        <p class="text-kecil">
          Dianggap diterima pada {formatDateTimeInZone(
            payment.deemed_at,
            settlement.store_timezone,
          )}
        </p>
        {#if rejecting === payment.id}
          <Pilihan
            label="Alasan menolak"
            name="reason"
            options={optionsOf(PAYMENT_REJECTION_REASONS)}
            bind:value={reason}
          />
          <Tombol variant="tolak" isBusy={action.isBusy} onclick={() => reject(payment.id)}
            >Kirim penolakan</Tombol
          >
        {:else}
          <div class="grid grid-cols-2 gap-2">
            <Tombol variant="setuju" isBusy={action.isBusy} onclick={() => confirm(payment.id)}
              >Uang diterima</Tombol
            >
            <Tombol variant="tolak" onclick={() => (rejecting = payment.id)}>Tolak</Tombol>
          </div>
        {/if}
      {/if}
    </article>
  {:else}
    <p class="text-kecil text-tinta-redup">Belum ada pembayaran.</p>
  {/each}
</section>
