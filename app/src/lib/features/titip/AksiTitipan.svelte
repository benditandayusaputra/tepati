<script lang="ts">
  import { photoStampText, type HandoverStage } from '#lib/domain/photo-stamp.ts';
  import FormPenolakan from '#lib/features/sanggahan/FormPenolakan.svelte';
  import { DROP_PROPOSAL_MEASURES } from '#lib/features/sanggahan/labels.ts';
  import { dropDisputeLines } from '#lib/features/sanggahan/subjects.ts';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ActionState } from './action.svelte';
  import FotoBukti from './FotoBukti.svelte';
  import { DROP_REJECTION_REASONS } from './labels';
  import type { DropDetail } from './records';

  interface Props {
    drop: DropDetail;
  }

  let { drop }: Props = $props();
  const action = new ActionState();
  let isRejecting = $state(false);
  let arrivalPhotos = $state<string[]>([]);
  let isByCourier = $state(false);

  function stamp(stage: HandoverStage) {
    return () =>
      photoStampText({
        documentNumber: drop.number,
        stage,
        takenAt: new Date(),
        timezone: drop.store_timezone,
      });
  }

  const confirmation = useConfirmation();
  const CANCEL_PROMPT = {
    title: 'Batalkan catatan titipan?',
    message: 'Catatan titipan ini dibatalkan untuk kedua pihak dan tidak bisa dipakai lagi.',
    confirmLabel: 'Batalkan catatan',
  };

  function post(path: string, success: string, body: unknown = {}) {
    void action.run({ method: 'POST', path: `/drops/${drop.id}${path}`, body, success });
  }

  function arrive() {
    const [photo] = arrivalPhotos;
    if (photo)
      post('/arrive', 'Surat Jalan ditandai tiba.', {
        photo_file_id: photo,
        by_courier: isByCourier,
      });
  }
</script>

<section
  aria-labelledby="aksi-titipan"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="aksi-titipan" class="text-judul-kartu font-bold">Tindakan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if drop.can_confirm && !isRejecting}
    <Tombol
      variant="setuju"
      isBusy={action.isBusy}
      onclick={() => post('/confirm', 'Titipan dikonfirmasi sesuai.')}>Sesuai</Tombol
    >
    <Tombol variant="tolak" onclick={() => (isRejecting = true)}>Tolak</Tombol>
  {:else if isRejecting}
    <FormPenolakan
      path="/drops/{drop.id}/reject"
      documentNumber={drop.number}
      timezone={drop.store_timezone}
      reasons={DROP_REJECTION_REASONS}
      measures={DROP_PROPOSAL_MEASURES}
      linesFor={() => dropDisputeLines(drop)}
      onCancel={() => (isRejecting = false)}
    />
  {/if}
  {#if drop.can_cancel}
    <Tombol
      variant="garis"
      isBusy={action.isBusy}
      onclick={() =>
        void confirmation.runAfterConfirm(CANCEL_PROMPT, () =>
          post('/cancel', 'Titipan dibatalkan.'),
        )}>Batalkan catatan</Tombol
    >
  {/if}
  {#if drop.can_receive}
    <Tombol href="/app/titipan/{drop.id}/terima">Isi bukti terima</Tombol>
  {/if}
  {#if drop.can_mark_arrived}
    <label class="flex min-h-11 items-center gap-3 text-kecil">
      <input type="checkbox" bind:checked={isByCourier} class="size-5 accent-karbon" />
      Foto serah terima dari kurir
    </label>
    <FotoBukti label="Ambil foto tiba" bind:photos={arrivalPhotos} stamp={stamp('TIBA')} max={1} />
    <Tombol isBusy={action.isBusy} disabled={arrivalPhotos.length === 0} onclick={arrive}
      >Tandai tiba</Tombol
    >
    <Tombol
      variant="tolak"
      isBusy={action.isBusy}
      onclick={() => post('/cancel-waybill', 'Surat Jalan dibatalkan.')}>Tidak jadi dikirim</Tombol
    >
  {/if}
  {#if !drop.can_confirm && !drop.can_cancel && !drop.can_receive && !drop.can_mark_arrived}
    <p class="text-kecil text-tinta-redup">Tidak ada tindakan untuk Anda saat ini.</p>
  {/if}
</section>
