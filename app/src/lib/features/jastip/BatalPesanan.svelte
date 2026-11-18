<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import type { CancelCode, JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();

  const BUTTON: Record<CancelCode, string> = {
    BUYER: 'Batalkan pesanan',
    JASTIPER: 'Batalkan pesanan',
    LATE: 'Batalkan karena terlambat',
  };
  const BODY: Record<CancelCode, string> = {
    BUYER:
      'Jastiper wajib mengembalikan seluruh uang yang sudah Anda bayar dalam 48 jam. Tidak ada potongan pembatalan sebelum belanja dimulai.',
    JASTIPER:
      'Pemesan mendapat pengembalian penuh dalam 48 jam dan pembatalan tercatat atas nama Anda.',
    LATE: 'Barang belum dikirim sampai lewat perkiraan tiba dan masa tenggang 3 hari. Jastiper wajib mengembalikan seluruh uang Anda dalam 48 jam. Barang tetap pada jastiper.',
  };
  const MAX_REASON = 500;

  const action = new ActionState();
  const toasts = useToasts();
  let isOpen = $state(false);
  let reason = $state('');
  let kind = $derived(order.actions.cancel_kind);
  let lateFrom = $derived(order.actions.late_from);

  function cancel() {
    void action.run({
      method: 'POST',
      path: `/jastip/orders/${order.id}/cancel`,
      body: { reason },
      onDone: () => {
        isOpen = false;
        toasts.show({ tone: 'berhasil', message: 'Pesanan dibatalkan.' });
      },
    });
  }
</script>

{#if kind || lateFrom}
  <section aria-labelledby="batal-pesanan" class="flex flex-col gap-3 rounded-kartu bg-lembar p-5">
    <h2 id="batal-pesanan" class="text-judul-kartu font-bold">Pembatalan</h2>
    {#if lateFrom && kind !== 'LATE'}
      <p class="text-kecil text-tinta-redup">
        Bisa dibatalkan karena terlambat mulai {formatDateTimeInZone(
          lateFrom,
          order.session.timezone,
        )}.
      </p>
    {/if}
    {#if kind}
      {@const label = BUTTON[kind]}
      {@const body = BODY[kind]}
      <Tombol variant="tolak" class="w-fit" onclick={() => (isOpen = true)}>{label}</Tombol>
      <Dialog title="Batalkan pesanan {order.number}?" bind:isOpen>
        <div class="mt-3 flex flex-col gap-3">
          <p class="text-kecil">{body}</p>
          {#if action.error}<p role="alert" class="font-semibold text-cap-merah">
              {action.error}
            </p>{/if}
          <IsianPanjang
            label="Alasan pembatalan"
            name="reason"
            required
            maxlength={MAX_REASON}
            bind:value={reason}
            error={action.fields.reason}
          />
        </div>
        {#snippet actions()}
          <Tombol variant="garis" onclick={() => (isOpen = false)}>Kembali</Tombol>
          <Tombol variant="tolak" onclick={cancel} isBusy={action.isBusy}>{label}</Tombol>
        {/snippet}
      </Dialog>
    {/if}
  </section>
{/if}

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
