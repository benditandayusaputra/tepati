<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import type { PaymentKind } from './types';

  interface Props {
    paymentID: string;
    kind: PaymentKind;
    subject: string;
  }

  let { paymentID, kind, subject }: Props = $props();

  interface KindCopy {
    accept: string;
    reject: string;
    title: string;
    body: string;
    rejected: string;
    accepted: string;
    path: string;
  }

  const COPY: Record<PaymentKind, KindCopy> = {
    PAYMENT: {
      accept: 'Uang diterima',
      reject: 'Tolak pembayaran',
      title: 'Tolak pembayaran?',
      body: 'Pemesan diberi tahu alasannya dan bisa mencatat pembayaran lagi.',
      rejected: 'Pembayaran ditolak. Pemesan sudah diberi tahu.',
      accepted: 'Pembayaran dikonfirmasi diterima.',
      path: 'payments',
    },
    REFUND: {
      accept: 'Uang kembali diterima',
      reject: 'Tolak pengembalian',
      title: 'Tolak pengembalian dana?',
      body: 'Jastiper diberi tahu alasannya dan wajib mencatat pengembalian lagi.',
      rejected: 'Pengembalian dana ditolak. Jastiper sudah diberi tahu.',
      accepted: 'Pengembalian dana dikonfirmasi diterima.',
      path: 'refunds',
    },
  };
  const MAX_REASON = 500;

  const action = new ActionState();
  const toasts = useToasts();
  let copy = $derived(COPY[kind]);
  let isRejecting = $state(false);
  let reason = $state('');

  function accept() {
    void action.run({
      method: 'POST',
      path: `/jastip/${copy.path}/${paymentID}/confirm`,
      success: copy.accepted,
    });
  }

  function reject() {
    const message = copy.rejected;
    void action.run({
      method: 'POST',
      path: `/jastip/${copy.path}/${paymentID}/reject`,
      body: { reason },
      onDone: () => {
        isRejecting = false;
        toasts.show({ tone: 'berhasil', message });
      },
    });
  }
</script>

<div class="flex flex-col gap-2">
  {#if action.error && !isRejecting}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{action.error}</p>
  {/if}
  <div class="flex flex-wrap gap-2">
    <Tombol onclick={accept} isBusy={action.isBusy}
      >{copy.accept}<span class="sr-only">&nbsp;{subject}</span></Tombol
    >
    <Tombol variant="tolak" onclick={() => (isRejecting = true)}
      >{copy.reject}<span class="sr-only">&nbsp;{subject}</span></Tombol
    >
  </div>
</div>

<Dialog title={copy.title} bind:isOpen={isRejecting}>
  <div class="mt-3 flex flex-col gap-3">
    <p class="text-kecil">{copy.body}</p>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <IsianPanjang
      label="Alasan menolak"
      name="reason"
      required
      maxlength={MAX_REASON}
      bind:value={reason}
      error={action.fields.reason}
    />
  </div>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isRejecting = false)}>Kembali</Tombol>
    <Tombol variant="tolak" onclick={reject} isBusy={action.isBusy}>{copy.reject}</Tombol>
  {/snippet}
</Dialog>
