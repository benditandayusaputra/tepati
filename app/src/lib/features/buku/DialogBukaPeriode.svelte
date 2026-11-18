<script lang="ts">
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    month: string;
    monthLabel: string;
    isOpen: boolean;
    onDone: (message: string) => void;
  }

  const REASON_MAX = 500;

  let { month, monthLabel, isOpen = $bindable(), onDone }: Props = $props();
  const action = new ActionState();
  let reason = $state('');

  function reopen(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/ledger/periods/${encodeURIComponent(month)}/reopen`,
      body: { reason },
      onDone: () => {
        isOpen = false;
        reason = '';
        onDone(`Periode ${monthLabel} dibuka kembali.`);
      },
    });
  }
</script>

<Dialog title="Buka kembali {monthLabel}" bind:isOpen>
  <form id="buka-periode" class="mt-4 flex flex-col gap-4" onsubmit={reopen}>
    <p class="text-kecil text-tinta-redup">
      Hanya periode tertutup terakhir yang bisa dibuka. Anda akan diminta konfirmasi identitas, dan
      alasannya tercatat di log audit.
    </p>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <IsianPanjang
      label="Alasan membuka kembali"
      name="reason"
      required
      maxlength={REASON_MAX}
      error={action.fields.reason}
      bind:value={reason}
    />
  </form>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
    <Tombol type="submit" form="buka-periode" isBusy={action.isBusy}>Buka kembali periode</Tombol>
  {/snippet}
</Dialog>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
