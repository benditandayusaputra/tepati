<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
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
  let isOpen = $state(false);
  let preview = $derived(order.actions.default_preview);
  let opensAt = $derived(order.actions.default_opens_at);

  function declare() {
    void action.run({
      method: 'POST',
      path: `/jastip/orders/${order.id}/default`,
      onDone: () => {
        isOpen = false;
        toasts.show({ tone: 'berhasil', message: LABELS.done });
      },
    });
  }
</script>

{#if order.actions.can_default && preview}
  <Tombol variant="tolak" onclick={() => (isOpen = true)}>{LABELS.button}</Tombol>
  <Dialog title={LABELS.title} bind:isOpen>
    <p class="mt-3 text-kecil angka">
      Pelunasan {formatRupiah(order.obligation)} belum dibayar 7 hari sejak Tagihan Akhir disetujui. Anda
      menahan upah {formatRupiah(preview.fee)} dan kompensasi {formatRupiah(preview.compensation)}.
      Sisa {formatRupiah(preview.refund)} wajib dikembalikan dalam 48 jam dan barang menjadi milik Anda.
    </p>
    {#if action.error}<p role="alert" class="mt-2 font-semibold text-cap-merah">
        {action.error}
      </p>{/if}
    {#snippet actions()}
      <Tombol variant="garis" onclick={() => (isOpen = false)}>{LABELS.back}</Tombol>
      <Tombol variant="tolak" onclick={declare} isBusy={action.isBusy}>{LABELS.button}</Tombol>
    {/snippet}
  </Dialog>
{:else if opensAt}
  <p class="text-kecil text-tinta-redup">
    Nyatakan wanprestasi bisa dipakai mulai {formatDateTimeInZone(opensAt, order.session.timezone)}.
  </p>
{/if}
