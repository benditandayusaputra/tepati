<script lang="ts">
  import AmbilFoto from '#lib/features/berkas/AmbilFoto.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ActionState, idempotencyKey } from './action.svelte';
  import { PAYMENT_METHODS } from './labels';
  import type { SettlementDetail } from './records';

  interface Props {
    settlement: SettlementDetail;
  }

  let { settlement }: Props = $props();
  const action = new ActionState();
  let amount = $state<number | null>((() => settlement.remaining - settlement.pending_total)());
  let method = $state('CASH');
  let proofID = $state<string | null>(null);
  let isCoolingAcked = $state(false);
  let key = idempotencyKey();

  let methods = $derived([
    { value: 'CASH', label: PAYMENT_METHODS.CASH ?? 'Tunai' },
    ...settlement.payment_methods.map((item) => ({
      value: item.method,
      label:
        `${PAYMENT_METHODS[item.method] ?? item.method} ${item.bank_name} ${item.account_holder}`.trim(),
    })),
  ]);
  let cooling = $derived(
    settlement.payment_methods.find(
      (item) =>
        item.method === method && item.cooling_until && new Date(item.cooling_until) > new Date(),
    ),
  );

  async function recordPayment(event: SubmitEvent) {
    event.preventDefault();
    const isSaved = await action.run({
      method: 'POST',
      path: `/settlements/${settlement.id}/payments`,
      body: {
        amount,
        method,
        proof_file_id: proofID,
        cooling_ack: isCoolingAcked,
        idempotency_key: key,
      },
      success: 'Pembayaran tercatat. Menunggu konfirmasi penitip.',
    });
    if (isSaved) key = idempotencyKey();
  }

  function receiveCash(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/settlements/${settlement.id}/cash`,
      body: { amount },
      success: 'Uang tunai tercatat diterima.',
    });
  }
</script>

<section
  aria-labelledby="bayar"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="bayar" class="text-judul-kartu font-bold">Pembayaran</h2>
  {#if action.message}<p role="status" class="font-semibold text-cap-hijau">
      {action.message}
    </p>{/if}
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if settlement.can_record_payment}
    <form class="flex flex-col gap-3" onsubmit={recordPayment}>
      <Pilihan label="Cara bayar" name="method" options={methods} bind:value={method} />
      <IsianRupiah label="Jumlah dibayar" name="amount" bind:amount error={action.fields.amount} />
      {#if method !== 'CASH'}
        <AmbilFoto
          label={proofID ? 'Ganti bukti bayar' : 'Unggah bukti bayar'}
          purpose="PAYMENT_PROOF"
          onUploaded={(id) => (proofID = id)}
        />
      {/if}
      {#if cooling}
        <label
          class="flex min-h-11 items-start gap-3 rounded-kontrol bg-salinan-jastip p-3 text-kecil"
        >
          <input
            type="checkbox"
            bind:checked={isCoolingAcked}
            class="mt-0.5 size-5 flex-none accent-karbon"
          />
          Rekening ini baru diganti. Saya sudah memastikan langsung ke penitip.
        </label>
      {/if}
      <Tombol type="submit" isBusy={action.isBusy}>Catat bayar</Tombol>
    </form>
  {/if}
  {#if settlement.can_receive_cash}
    <form class="flex flex-col gap-3" onsubmit={receiveCash}>
      <IsianRupiah
        label="Uang tunai diterima"
        name="amount"
        bind:amount
        error={action.fields.amount}
      />
      <Tombol type="submit" isBusy={action.isBusy}>Terima tunai</Tombol>
    </form>
  {/if}
  {#if settlement.can_write_off}
    <Tombol
      variant="garis"
      isBusy={action.isBusy}
      onclick={() =>
        action.run({
          method: 'POST',
          path: `/settlements/${settlement.id}/write-off`,
          success: 'Selisih ditutup. Setoran lunas.',
        })}
    >
      Tutup selisih
    </Tombol>
  {/if}
  {#if !settlement.can_record_payment && !settlement.can_receive_cash && !settlement.can_write_off}
    <p class="text-kecil text-tinta-redup">Tidak ada pembayaran yang perlu dicatat saat ini.</p>
  {/if}
</section>
