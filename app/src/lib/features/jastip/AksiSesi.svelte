<script lang="ts">
  import { goto } from '$app/navigation';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import type { JastipSession, SessionActions } from './types';

  interface Props {
    session: JastipSession;
    actions: SessionActions;
    hasItems: boolean;
  }

  let { session, actions: flags, hasItems }: Props = $props();

  const LABELS = {
    editDraft: 'Ubah draf',
    edit: 'Ubah sesi',
    open: 'Tandatangani Syarat Sesi dan buka',
    opened: 'Syarat Sesi ditandatangani. Sesi menerima pesanan.',
    emptyCatalog: 'Tambahkan minimal satu barang sebelum membuka sesi.',
    close: 'Tutup pesanan sekarang',
    closeTitle: 'Tutup penerimaan pesanan?',
    closeBody:
      'Sesi berhenti menerima pesanan baru. Anda bisa membukanya lagi dengan memperpanjang batas pesan atau menambah kuota sebelum belanja dimulai.',
    closed: 'Sesi ditutup. Pesanan baru tidak diterima lagi.',
    cancel: 'Batalkan sesi',
    cancelBody:
      'Semua pesanan di sesi ini ikut dibatalkan atas nama Anda. Uang yang sudah dibayar pemesan wajib dikembalikan penuh dalam 48 jam. Langkah ini tidak bisa diurungkan.',
    reason: 'Alasan pembatalan',
    cancelled: 'Sesi dibatalkan. Pemesan sudah diberi tahu.',
    duplicate: 'Duplikat sebagai draf',
    duplicated: 'Draf baru dibuat dari sesi ini. Periksa jadwal sebelum membuka.',
    shopping: 'Buka daftar belanja',
    back: 'Kembali',
  };
  const SHOPPING_STATUSES = new Set(['SHOPPING', 'DELIVERING']);
  const MAX_REASON = 500;

  const action = new ActionState();
  const toasts = useToasts();
  let isClosing = $state(false);
  let isCancelling = $state(false);
  let reason = $state('');
  let isDraft = $derived(session.status === 'DRAFT');
  let base = $derived(`/jastip/sessions/${session.id}`);

  function done(message: string) {
    toasts.show({ tone: 'berhasil', message });
  }

  function open() {
    void action.run({ method: 'POST', path: `${base}/open`, success: LABELS.opened });
  }

  function close() {
    isClosing = false;
    void action.run({ method: 'POST', path: `${base}/close`, onDone: () => done(LABELS.closed) });
  }

  function cancel() {
    void action.run({
      method: 'POST',
      path: `${base}/cancel`,
      body: { reason },
      onDone: () => {
        isCancelling = false;
        done(LABELS.cancelled);
      },
    });
  }

  function duplicate() {
    void action.run<{ id: string }>({
      method: 'POST',
      path: `${base}/duplicate`,
      onDone: async (created) => {
        done(LABELS.duplicated);
        await goto(`/app/jastip/sesi/${created.id}`);
      },
    });
  }
</script>

<div class="flex flex-col gap-2">
  {#if action.error && !isCancelling}
    <p role="alert" class="font-semibold text-cap-merah">{action.error}</p>
  {/if}
  <div class="flex flex-wrap gap-3">
    {#if isDraft}
      <Tombol variant="garis" href="/app/jastip/sesi/{session.id}/ubah">{LABELS.editDraft}</Tombol>
      <Tombol onclick={open} isBusy={action.isBusy} disabled={!hasItems}>{LABELS.open}</Tombol>
    {:else if flags.can_adjust}
      <Tombol variant="garis" href="/app/jastip/sesi/{session.id}/ubah">{LABELS.edit}</Tombol>
    {/if}
    {#if flags.can_close}
      <Tombol variant="garis" onclick={() => (isClosing = true)}>{LABELS.close}</Tombol>
    {/if}
    {#if SHOPPING_STATUSES.has(session.status)}
      <Tombol href="/app/jastip/sesi/{session.id}/belanja">{LABELS.shopping}</Tombol>
    {/if}
    {#if flags.can_cancel}
      <Tombol variant="tolak" onclick={() => (isCancelling = true)}>{LABELS.cancel}</Tombol>
    {/if}
    {#if !isDraft}
      <Tombol variant="garis" onclick={duplicate}>{LABELS.duplicate}</Tombol>
    {/if}
  </div>
  {#if isDraft && !hasItems}<p class="text-kecil text-tinta-redup">{LABELS.emptyCatalog}</p>{/if}
  {#if action.message}<p role="status" class="font-semibold">{action.message}</p>{/if}
</div>

<Dialog title={LABELS.closeTitle} bind:isOpen={isClosing}>
  <p class="mt-3 text-kecil">{LABELS.closeBody}</p>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isClosing = false)}>{LABELS.back}</Tombol>
    <Tombol onclick={close}>{LABELS.close}</Tombol>
  {/snippet}
</Dialog>

<Dialog title="Batalkan sesi {session.title}?" bind:isOpen={isCancelling}>
  <div class="mt-3 flex flex-col gap-3">
    <p class="text-kecil">{LABELS.cancelBody}</p>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <IsianPanjang
      label={LABELS.reason}
      name="reason"
      maxlength={MAX_REASON}
      required
      bind:value={reason}
      error={action.fields.reason}
    />
  </div>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isCancelling = false)}>{LABELS.back}</Tombol>
    <Tombol variant="tolak" onclick={cancel} isBusy={action.isBusy}>{LABELS.cancel}</Tombol>
  {/snippet}
</Dialog>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
