<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { DeliveryPlan } from './types';

  interface Props {
    plan: DeliveryPlan;
  }

  let { plan }: Props = $props();
  const action = new ActionState();
  let mode = $state<'pilih' | 'usul' | 'alasan'>('pilih');
  let date = $state('');
  let start = $state('');
  let end = $state('');
  let reason = $state('');
  let reasonPath = $derived(plan.my_side === 'STORE' ? '/decline' : '/cancel');

  function post(suffix: string, success: string, body: unknown = {}) {
    void action
      .run({ method: 'POST', path: `/delivery-plans/${plan.id}${suffix}`, body, success })
      .then((isDone) => {
        if (isDone) mode = 'pilih';
      });
  }

  function propose(event: SubmitEvent) {
    event.preventDefault();
    post('/propose', 'Usulan jam terkirim.', {
      start_local: `${date}T${start}`,
      end_local: `${date}T${end}`,
    });
  }

  function withReason(event: SubmitEvent) {
    event.preventDefault();
    post(reasonPath, 'Jawaban terkirim.', { reason });
  }
</script>

<section
  aria-labelledby="aksi-rencana"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="aksi-rencana" class="text-judul-kartu font-bold">Tindakan</h2>
  {#if action.message}<p role="status" class="font-semibold text-cap-hijau">
      {action.message}
    </p>{/if}
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if mode === 'usul'}
    <form class="flex flex-col gap-3" onsubmit={propose}>
      <Isian label="Tanggal usulan" name="date" type="date" required bind:value={date} />
      <div class="grid grid-cols-2 gap-3">
        <Isian label="Mulai usulan" name="start" type="time" required bind:value={start} />
        <Isian label="Selesai usulan" name="end" type="time" required bind:value={end} />
      </div>
      <Tombol type="submit" isBusy={action.isBusy}>Kirim usulan jam</Tombol>
    </form>
  {:else if mode === 'alasan'}
    <form class="flex flex-col gap-3" onsubmit={withReason}>
      <Isian label="Alasan" name="reason" required maxlength={200} bind:value={reason} />
      <Tombol type="submit" variant="tolak" isBusy={action.isBusy}>Kirim</Tombol>
    </form>
  {:else}
    {#if plan.can_confirm}
      <Tombol
        variant="setuju"
        isBusy={action.isBusy}
        onclick={() => post('/confirm', 'Rencana dikonfirmasi.')}>Siap terima</Tombol
      >
      <Tombol variant="garis" onclick={() => (mode = 'usul')}>Usulkan jam lain</Tombol>
      <Tombol variant="tolak" onclick={() => (mode = 'alasan')}>Tidak bisa</Tombol>
    {/if}
    {#if plan.can_accept}
      <Tombol
        variant="setuju"
        isBusy={action.isBusy}
        onclick={() => post('/accept-proposal', 'Jam baru disetujui.')}>Setuju jam baru</Tombol
      >
    {/if}
    {#if plan.can_cancel}
      <Tombol variant="tolak" onclick={() => (mode = 'alasan')}>Batalkan rencana</Tombol>
    {/if}
    {#if plan.can_fail}
      <Tombol
        href="/app/antar/gagal/baru?mitra={plan.partnership_id}&rencana={plan.id}"
        variant="tolak">Catat antar gagal</Tombol
      >
    {/if}
    {#if plan.can_no_show}
      <Tombol
        variant="tolak"
        isBusy={action.isBusy}
        onclick={() => post('/no-show', 'Ditandai penitip tidak datang.')}
        >Penitip tidak datang</Tombol
      >
    {/if}
  {/if}
</section>
