<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let partnership = $derived(data.partnership);
  const action = new ActionState();
  const confirmation = useConfirmation();
  let effectiveOn = $state('');
  let reason = $state('');

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    const isConfirmed = await confirmation.ask({
      title: `Akhiri kemitraan dengan ${partnership.partner_name}?`,
      message: 'Pengakhiran diajukan ke mitra. Retur akhir dan Setoran akhir tetap harus selesai.',
      confirmLabel: 'Ajukan pengakhiran',
    });
    if (!isConfirmed) return;
    void action.run({
      method: 'POST',
      path: `/partnerships/${partnership.id}/ending`,
      body: { effective_on: effectiveOn, reason },
      success: 'Pengakhiran diajukan. Selesaikan langkah yang tersisa.',
    });
  }

  async function withdraw() {
    const isConfirmed = await confirmation.ask({
      title: 'Tarik pengajuan pengakhiran?',
      message: 'Kemitraan kembali aktif seperti sebelum pengakhiran diajukan.',
      confirmLabel: 'Tarik pengajuan',
      tone: 'biasa',
    });
    if (!isConfirmed) return;
    void action.run({
      method: 'DELETE',
      path: `/partnerships/${partnership.id}/ending`,
      success: 'Pengakhiran ditarik.',
    });
  }
</script>

<svelte:head>
  <title>Akhiri kemitraan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Akhiri kemitraan dengan {partnership.partner_name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Tanggal berakhir paling cepat 7 hari dari hari ini. Retur akhir, Setoran akhir, dan Berita Acara
  Pengakhiran tetap harus diselesaikan.
</p>

{#if partnership.blockers.length > 0}
  <section class="mt-5 max-w-[640px] rounded-kartu bg-salinan-jastip p-4" aria-labelledby="langkah">
    <h2 id="langkah" class="font-bold">Langkah yang tersisa</h2>
    <ul class="mt-2 flex list-disc flex-col gap-1 pl-5 text-kecil">
      {#each partnership.blockers as blocker (blocker.kind)}
        <li>
          {blocker.label}.
          <a
            href="/app/mitra/{partnership.id}?tab={blocker.kind === 'STOCK'
              ? 'hitung'
              : blocker.kind === 'SETTLEMENT'
                ? 'setoran'
                : 'ringkasan'}">Buka</a
          >
        </li>
      {/each}
    </ul>
  </section>
{/if}

{#if partnership.status === 'ACTIVE'}
  <form class="mt-6 flex max-w-[640px] flex-col gap-4" onsubmit={(event) => void submit(event)}>
    <Isian
      label="Tanggal berakhir"
      name="effective_on"
      type="date"
      required
      bind:value={effectiveOn}
      error={action.fields.effective_on}
    />
    <IsianPanjang
      label="Alasan"
      name="reason"
      maxlength={500}
      required
      bind:value={reason}
      error={action.fields.reason}
    />
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <Tombol type="submit" variant="tolak" isBusy={action.isBusy}>Ajukan pengakhiran</Tombol>
  </form>
{:else if partnership.status === 'ENDING'}
  <Tombol class="mt-6" variant="garis" isBusy={action.isBusy} onclick={() => void withdraw()}
    >Tarik pengajuan pengakhiran</Tombol
  >
{/if}
