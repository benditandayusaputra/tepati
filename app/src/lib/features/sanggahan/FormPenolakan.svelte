<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { changedProposal, type ProposalInputs } from './proposal';
  import type { DisputeLine } from './types';

  interface Props {
    path: string;
    documentNumber: string;
    timezone: string;
    reasons: Record<string, string>;
    measures: Record<string, string>;
    linesFor: (reason: string) => DisputeLine[];
    onCancel: () => void;
  }

  let { path, documentNumber, timezone, reasons, measures, linesFor, onCancel }: Props = $props();
  const action = new ActionState();
  const firstReason = () => Object.keys(reasons)[0] ?? '';
  let reason = $state(firstReason());
  let note = $state('');
  let photos = $state<string[]>([]);
  let values = $state<ProposalInputs>({});
  let measure = $derived(measures[reason] ?? null);
  let lines = $derived(linesFor(reason));

  function stamp() {
    return photoStampText({ documentNumber, takenAt: new Date(), timezone });
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path,
      body: {
        reason,
        note,
        proposal: measure === null ? {} : changedProposal(lines, values),
        evidence_file_ids: photos,
      },
      success: 'Penolakan terkirim dan sanggahan dibuka.',
    });
  }
</script>

<form class="flex flex-col gap-3" onsubmit={submit}>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <Pilihan label="Alasan" name="reason" options={optionsOf(reasons)} bind:value={reason} />
  {#if measure !== null}
    <fieldset class="flex flex-col gap-2">
      <legend class="text-kecil font-semibold">Usulan koreksi: {measure}</legend>
      {#each lines as line (line.key)}
        <Isian
          label="{measure} {line.label}"
          name="proposal-{line.key}"
          type="number"
          inputmode="numeric"
          min="0"
          placeholder={String(line.recorded)}
          hint="Tercatat {line.recorded}"
          bind:value={values[line.key]}
        />
      {/each}
      {#if action.fields.proposal}
        <p class="text-[13px] font-semibold text-cap-merah">{action.fields.proposal}</p>
      {/if}
    </fieldset>
  {/if}
  <IsianPanjang
    label="Catatan"
    name="note"
    maxlength={1000}
    required
    hint="Paling sedikit 20 karakter."
    bind:value={note}
    error={action.fields.note}
  />
  <FotoBukti label="Lampirkan foto bukti" bind:photos {stamp} max={5} />
  <div class="grid grid-cols-2 gap-3">
    <Tombol variant="garis" onclick={onCancel}>Batal</Tombol>
    <Tombol type="submit" variant="tolak" isBusy={action.isBusy}>Kirim penolakan</Tombol>
  </div>
</form>
