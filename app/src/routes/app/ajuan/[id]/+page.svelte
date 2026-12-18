<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import KeputusanAjuan from '#lib/features/titip/KeputusanAjuan.svelte';
  import { PROPOSAL_STATUS } from '#lib/features/titip/labels.ts';
  import PratinjauPerjanjian from '#lib/features/titip/PratinjauPerjanjian.svelte';
  import RevisiAjuan from '#lib/features/titip/RevisiAjuan.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let proposal = $derived(data.proposal);
  let current = $derived(proposal.revisions[proposal.revisions.length - 1]);
  let turnNote = $derived(
    proposal.is_my_turn
      ? 'giliran Anda menanggapi'
      : `menunggu tanggapan dari ${proposal.other_name}`,
  );
  const withdrawal = new ActionState();
  const confirmation = useConfirmation();
  const WITHDRAW_PROMPT = {
    title: 'Tarik ajuan?',
    message: 'Ajuan ini berhenti berlaku dan mitra tidak bisa menanggapinya lagi.',
    confirmLabel: 'Tarik ajuan',
  };

  function withdraw() {
    void withdrawal.run({
      method: 'POST',
      path: `/proposals/${proposal.id}/withdraw`,
      success: 'Ajuan ditarik.',
    });
  }
</script>

<svelte:head>
  <title>Ajuan {proposal.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Ajuan dengan {proposal.other_name}</h1>
<p class="mt-1 text-tinta-redup">
  <span class="font-mono">{proposal.number}</span>, {PROPOSAL_STATUS[
    proposal.status
  ]}{#if proposal.status === 'OPEN'}, {turnNote}, berlaku sampai {formatDate(
      proposal.expires_at,
    )}{/if}
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <div class="flex flex-col gap-4">
    {#if current}
      <RevisiAjuan revision={current} />
    {/if}
    <PratinjauPerjanjian text={proposal.text} heading="Isi perjanjian yang ditawarkan" />
    {#if proposal.revisions.length > 1}
      <h2 class="text-judul-kartu font-bold">Riwayat tawar-menawar</h2>
      {#each proposal.revisions.slice(0, -1).reverse() as revision (revision.no)}
        <RevisiAjuan {revision} />
      {/each}
    {/if}
  </div>
  <div class="flex flex-col gap-4">
    {#if proposal.status === 'OPEN' && proposal.is_my_turn && current}
      <KeputusanAjuan {proposal} {current} />
    {:else if proposal.status === 'OPEN'}
      <section class="rounded-kartu bg-lembar p-5 shadow-lembar">
        <p role="status" class="font-semibold text-cap-hijau">
          {proposal.revisions.length > 1 ? 'Tawaran' : 'Ajuan'} Anda sudah ditandatangani dan dikirim.
        </p>
        <p class="mt-1 text-kecil">Menunggu tanggapan dari {proposal.other_name}.</p>
        {#if withdrawal.error}
          <p role="alert" class="mt-2 text-kecil font-semibold text-cap-merah">
            {withdrawal.error}
          </p>
        {/if}
        <Tombol
          class="mt-3 w-full"
          variant="tolak"
          isBusy={withdrawal.isBusy}
          onclick={() => void confirmation.runAfterConfirm(WITHDRAW_PROMPT, withdraw)}
          >Tarik ajuan</Tombol
        >
      </section>
    {:else if proposal.status === 'ACCEPTED'}
      <section class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar">
        <p role="status" class="font-semibold text-cap-hijau">Perjanjian Kerja Sama berlaku.</p>
        {#if current}
          <Tombol href="/app/dokumen/{current.offer_document_id}">Lihat perjanjian</Tombol>
        {/if}
        {#if proposal.partnership_id}
          <Tombol variant="garis" href="/app/mitra/{proposal.partnership_id}"
            >Buka halaman mitra</Tombol
          >
        {/if}
      </section>
    {:else if proposal.decision_reason}
      <p class="rounded-kartu bg-lembar p-5 text-kecil shadow-lembar">
        Alasan: {proposal.decision_reason}
      </p>
    {/if}
  </div>
</div>
