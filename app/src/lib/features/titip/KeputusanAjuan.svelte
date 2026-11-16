<script lang="ts">
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ActionState } from './action.svelte';
  import FormProdukAjuan from './FormProdukAjuan.svelte';
  import FormSyarat from './FormSyarat.svelte';
  import { ProposalForm, itemsFromRevision } from './proposal.svelte';
  import type { ProposalDetail, Revision } from './types';

  interface Props {
    proposal: ProposalDetail;
    current: Revision;
  }

  let { proposal, current }: Props = $props();
  const decision = new ActionState();
  const counterForm = new ProposalForm(() => ({
    terms: { ...current.terms },
    items: itemsFromRevision(current),
  }));
  let mode = $state<'pilih' | 'tawar' | 'tolak'>('pilih');
  let isStatementAccepted = $state(false);
  let reason = $state('');

  function accept(event: SubmitEvent) {
    event.preventDefault();
    void decision.run({
      method: 'POST',
      path: `/proposals/${proposal.id}/accept`,
      body: { statement_accepted: isStatementAccepted },
      success: 'Perjanjian Kerja Sama berlaku. Kemitraan sudah aktif.',
    });
  }

  async function counter(event: SubmitEvent) {
    event.preventDefault();
    if (await counterForm.counter(proposal.id)) mode = 'pilih';
  }

  function decline(event: SubmitEvent) {
    event.preventDefault();
    void decision.run({
      method: 'POST',
      path: `/proposals/${proposal.id}/decline`,
      body: { reason },
      success: 'Ajuan ditolak.',
    });
  }
</script>

<section
  aria-labelledby="keputusan"
  class="flex flex-col gap-4 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="keputusan" class="text-judul-kartu font-bold">Keputusan Anda</h2>
  {#if decision.message || counterForm.action.message}
    <p role="status" class="font-semibold text-cap-hijau">
      {decision.message || counterForm.action.message}
    </p>
  {/if}
  {#if decision.error}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{decision.error}</p>
  {/if}
  {#if mode === 'pilih'}
    <form class="flex flex-col gap-3" onsubmit={accept}>
      <label class="flex min-h-11 items-start gap-3 text-kecil">
        <input
          type="checkbox"
          bind:checked={isStatementAccepted}
          class="mt-0.5 size-5 flex-none accent-karbon"
        />
        <span
          >Saya menerima penawaran ini tanpa perubahan dan menandatanganinya secara elektronik.</span
        >
      </label>
      {#if decision.fields.statement}
        <p class="text-kecil font-semibold text-cap-merah">{decision.fields.statement}</p>
      {/if}
      <Tombol type="submit" variant="setuju" isBusy={decision.isBusy}
        >Terima dan tandatangani</Tombol
      >
    </form>
    <div class="grid grid-cols-2 gap-3">
      <Tombol variant="garis" onclick={() => (mode = 'tawar')}>Tawar</Tombol>
      <Tombol variant="tolak" onclick={() => (mode = 'tolak')}>Tolak</Tombol>
    </div>
  {:else if mode === 'tawar'}
    <form class="flex flex-col gap-5" onsubmit={counter}>
      <FormProdukAjuan bind:items={counterForm.items} isLocked errors={counterForm.action.fields} />
      {#if proposal.kind === 'NEW'}
        <FormSyarat bind:terms={counterForm.terms} errors={counterForm.action.fields} />
      {/if}
      <IsianPanjang
        label="Pesan untuk mitra"
        name="message"
        maxlength={500}
        bind:value={counterForm.message}
      />
      {#if counterForm.action.error}
        <p role="alert" class="text-kecil font-semibold text-cap-merah">
          {counterForm.action.error}
        </p>
      {/if}
      <div class="grid grid-cols-2 gap-3">
        <Tombol variant="garis" onclick={() => (mode = 'pilih')}>Batal</Tombol>
        <Tombol type="submit" isBusy={counterForm.action.isBusy}>Tandatangani tawaran</Tombol>
      </div>
    </form>
  {:else}
    <form class="flex flex-col gap-3" onsubmit={decline}>
      <IsianPanjang
        label="Alasan menolak"
        name="reason"
        maxlength={500}
        required
        bind:value={reason}
        error={decision.fields.reason}
      />
      <div class="grid grid-cols-2 gap-3">
        <Tombol variant="garis" onclick={() => (mode = 'pilih')}>Batal</Tombol>
        <Tombol type="submit" variant="tolak" isBusy={decision.isBusy}>Tolak ajuan</Tombol>
      </div>
    </form>
  {/if}
</section>

<KonfirmasiIdentitas bind:isOpen={decision.needsStepUp} onConfirmed={() => decision.resume()} />
<KonfirmasiIdentitas
  bind:isOpen={counterForm.action.needsStepUp}
  onConfirmed={() => counterForm.action.resume()}
/>
