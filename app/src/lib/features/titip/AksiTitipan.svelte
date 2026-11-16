<script lang="ts">
  import { photoStampText, type HandoverStage } from '#lib/domain/photo-stamp.ts';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ActionState } from './action.svelte';
  import FotoBukti from './FotoBukti.svelte';
  import { DROP_REJECTION_REASONS, optionsOf } from './labels';
  import type { DropDetail } from './records';

  interface Props {
    drop: DropDetail;
  }

  let { drop }: Props = $props();
  const action = new ActionState();
  let isRejecting = $state(false);
  let reason = $state('QTY_MISMATCH');
  let note = $state('');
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

  function post(path: string, success: string, body: unknown = {}) {
    void action.run({ method: 'POST', path: `/drops/${drop.id}${path}`, body, success });
  }

  function reject(event: SubmitEvent) {
    event.preventDefault();
    post('/reject', 'Titipan ditolak dan sanggahan dibuka.', { reason, note, proposal: {} });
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
  {#if action.message}<p role="status" class="font-semibold text-cap-hijau">
      {action.message}
    </p>{/if}
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if drop.can_confirm && !isRejecting}
    <Tombol
      variant="setuju"
      isBusy={action.isBusy}
      onclick={() => post('/confirm', 'Titipan dikonfirmasi sesuai.')}>Sesuai</Tombol
    >
    <Tombol variant="tolak" onclick={() => (isRejecting = true)}>Tolak</Tombol>
  {:else if isRejecting}
    <form class="flex flex-col gap-3" onsubmit={reject}>
      <Pilihan
        label="Alasan"
        name="reason"
        options={optionsOf(DROP_REJECTION_REASONS)}
        bind:value={reason}
      />
      <IsianPanjang
        label="Catatan"
        name="note"
        maxlength={1000}
        required
        bind:value={note}
        error={action.fields.note}
      />
      <div class="grid grid-cols-2 gap-3">
        <Tombol variant="garis" onclick={() => (isRejecting = false)}>Batal</Tombol>
        <Tombol type="submit" variant="tolak" isBusy={action.isBusy}>Kirim penolakan</Tombol>
      </div>
    </form>
  {/if}
  {#if drop.can_cancel}
    <Tombol
      variant="garis"
      isBusy={action.isBusy}
      onclick={() => post('/cancel', 'Titipan dibatalkan.')}>Batalkan catatan</Tombol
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
