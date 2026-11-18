<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import type { JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();

  const LABELS = {
    button: 'Nyatakan wanprestasi',
    title: 'Nyatakan pemesan wanprestasi?',
    back: 'Kembali',
    done: 'Pesanan dinyatakan wanprestasi.',
  };

  const action = new ActionState();
  const toasts = useToasts();
  const confirmation = useConfirmation();
  let preview = $derived(order.actions.default_preview);
  let opensAt = $derived(order.actions.default_opens_at);

  async function declare(message: string) {
    const isConfirmed = await confirmation.ask({
      title: LABELS.title,
      message,
      confirmLabel: LABELS.button,
      cancelLabel: LABELS.back,
    });
    if (!isConfirmed) return;
    void action.run({
      method: 'POST',
      path: `/jastip/orders/${order.id}/default`,
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: LABELS.done });
      },
    });
  }

  function consequenceOf(fee: number, compensation: number, refund: number): string {
    return `Pelunasan ${formatRupiah(order.obligation)} belum dibayar 7 hari sejak Tagihan Akhir disetujui. Anda menahan upah ${formatRupiah(fee)} dan kompensasi ${formatRupiah(compensation)}. Sisa ${formatRupiah(refund)} wajib dikembalikan dalam 48 jam dan barang menjadi milik Anda.`;
  }
</script>

{#if order.actions.can_default && preview}
  {@const consequence = consequenceOf(preview.fee, preview.compensation, preview.refund)}
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <Tombol variant="tolak" isBusy={action.isBusy} onclick={() => void declare(consequence)}>
    {LABELS.button}
  </Tombol>
{:else if opensAt}
  <p class="text-kecil text-tinta-redup">
    Nyatakan wanprestasi bisa dipakai mulai {formatDateTimeInZone(opensAt, order.session.timezone)}.
  </p>
{/if}
