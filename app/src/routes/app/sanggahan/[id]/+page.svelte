<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import AksiSanggahan from '#lib/features/sanggahan/AksiSanggahan.svelte';
  import HasilSanggahan from '#lib/features/sanggahan/HasilSanggahan.svelte';
  import { deadlineOf } from '#lib/features/sanggahan/deadline.ts';
  import {
    DISPUTE_REASONS,
    DISPUTE_STATUS,
    SUBJECT_LABELS,
    sideName,
  } from '#lib/features/sanggahan/labels.ts';
  import RiwayatSanggahan from '#lib/features/sanggahan/RiwayatSanggahan.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let dispute = $derived(data.dispute);
  let deadline = $derived(deadlineOf(dispute, data.now));
  let claimant = $derived(
    sideName(dispute.claimant_side, dispute.store_name, dispute.consignor_name),
  );
</script>

<svelte:head>
  <title>Sanggahan {dispute.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Sanggahan {dispute.number}</h1>
<p class="mt-1 text-tinta-redup">
  {DISPUTE_STATUS[dispute.status] ?? dispute.status}. Atas
  <a class="font-semibold text-tinta underline" href={dispute.subject.link}
    >{SUBJECT_LABELS[dispute.subject.type]} {dispute.subject.number}</a
  >, dibuka {claimant} pada {formatDate(dispute.created_at)}.
</p>
{#if deadline}<p class="mt-2 font-semibold text-cap-merah">{deadline}</p>{/if}

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <div class="flex flex-col gap-4">
    <section aria-labelledby="alasan" class="rounded-kartu bg-lembar p-5 shadow-lembar">
      <h2 id="alasan" class="text-judul-kartu font-bold">
        {DISPUTE_REASONS[dispute.reason] ?? dispute.reason}
      </h2>
      <p class="mt-2 text-kecil">{dispute.note}</p>
      <p class="mt-2 text-[13px] text-tinta-redup">
        {dispute.is_bounded
          ? 'Usulan terakhir berbatas, sehingga berlaku bila pihak yang mendapat giliran diam 72 jam.'
          : 'Usulan terakhir berjenis nilai, sehingga tidak pernah berlaku karena diam.'}
      </p>
    </section>
    <RiwayatSanggahan {dispute} />
  </div>
  <div class="flex flex-col gap-4">
    <AksiSanggahan {dispute} />
    <HasilSanggahan {dispute} />
  </div>
</div>
