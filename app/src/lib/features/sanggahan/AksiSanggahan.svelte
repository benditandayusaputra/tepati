<script lang="ts">
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { changedProposal, type ProposalInputs } from './proposal';
  import type { DisputeDetail } from './types';

  interface Props {
    dispute: DisputeDetail;
  }

  let { dispute }: Props = $props();
  const action = new ActionState();
  const confirmation = useConfirmation();
  const WITHDRAW_PROMPT = {
    title: 'Tarik sanggahan?',
    message: 'Sanggahan ditutup dan catatan kembali seperti semula.',
    confirmLabel: 'Tarik sanggahan',
  };
  let mode = $state<'pilih' | 'usul' | 'pertahankan'>('pilih');
  let note = $state('');
  let values = $state<ProposalInputs>({});
  let path = $derived(`/disputes/${dispute.id}`);

  function post(suffix: string, success: string, body?: unknown) {
    void action.run({ method: 'POST', path: path + suffix, body, success }).then((isDone) => {
      if (isDone) mode = 'pilih';
    });
  }

  function propose(event: SubmitEvent) {
    event.preventDefault();
    post('/propose', 'Usulan terkirim.', {
      proposal: changedProposal(dispute.subject.lines, values),
      note,
      evidence_file_ids: [],
    });
  }

  function maintain(event: SubmitEvent) {
    event.preventDefault();
    post('/maintain', 'Catatan dipertahankan. Sanggahan butuh penyelesaian.', { note });
  }
</script>

<section
  aria-labelledby="aksi-sanggahan"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="aksi-sanggahan" class="text-judul-kartu font-bold">Tindakan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if mode === 'usul'}
    <form class="flex flex-col gap-3" onsubmit={propose}>
      {#each dispute.subject.lines as line (line.key)}
        <Isian
          label="{dispute.subject.measure} {line.label}"
          name="usulan-{line.key}"
          type="number"
          inputmode="numeric"
          min="0"
          hint="Tercatat {line.recorded}"
          bind:value={values[line.key]}
        />
      {/each}
      <IsianPanjang
        label="Catatan"
        name="note"
        maxlength={1000}
        bind:value={note}
        error={action.fields.note}
      />
      <div class="grid grid-cols-2 gap-3">
        <Tombol variant="garis" onclick={() => (mode = 'pilih')}>Batal</Tombol>
        <Tombol type="submit" isBusy={action.isBusy}>Kirim usulan</Tombol>
      </div>
    </form>
  {:else if mode === 'pertahankan'}
    <form class="flex flex-col gap-3" onsubmit={maintain}>
      <IsianPanjang
        label="Alasan"
        name="note"
        maxlength={1000}
        required
        bind:value={note}
        error={action.fields.note}
      />
      <div class="grid grid-cols-2 gap-3">
        <Tombol variant="garis" onclick={() => (mode = 'pilih')}>Batal</Tombol>
        <Tombol type="submit" variant="tolak" isBusy={action.isBusy}>Pertahankan catatan</Tombol>
      </div>
    </form>
  {:else}
    {#if dispute.allowed.accept}
      <Tombol
        variant="setuju"
        isBusy={action.isBusy}
        onclick={() => post('/accept', 'Usulan diterima. Koreksi berlaku.')}>Terima usulan</Tombol
      >
    {/if}
    {#if dispute.allowed.propose}
      <Tombol variant="garis" onclick={() => (mode = 'usul')}>Ajukan usulan lain</Tombol>
    {/if}
    {#if dispute.allowed.maintain}
      <Tombol variant="tolak" onclick={() => (mode = 'pertahankan')}>Pertahankan catatan</Tombol>
    {/if}
    {#if dispute.allowed.withdraw}
      <Tombol
        variant="garis"
        isBusy={action.isBusy}
        onclick={() =>
          void confirmation.runAfterConfirm(WITHDRAW_PROMPT, () =>
            post('/withdraw', 'Sanggahan ditarik.'),
          )}>Tarik sanggahan</Tombol
      >
    {/if}
    {#if !dispute.allowed.accept && !dispute.allowed.propose && !dispute.allowed.withdraw}
      <p class="text-kecil text-tinta-redup">Tidak ada tindakan untuk Anda saat ini.</p>
    {/if}
  {/if}
</section>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
