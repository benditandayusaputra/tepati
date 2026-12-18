<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import DaftarSanggahan from '#lib/features/sanggahan/DaftarSanggahan.svelte';
  import FormPenolakan from '#lib/features/sanggahan/FormPenolakan.svelte';
  import { COUNT_PROPOSAL_MEASURES } from '#lib/features/sanggahan/labels.ts';
  import { applicableReasons, countDisputeLines } from '#lib/features/sanggahan/subjects.ts';
  import {
    COUNT_REJECTION_REASONS,
    COUNT_STATUS,
    RETURN_REASONS,
    stampOf,
  } from '#lib/features/titip/labels.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import LembarNota from '#lib/ui/LembarNota.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let count = $derived(data.count);
  let mark = $derived(stampOf(count.status));
  let rejectionLinesFor = $derived((reason: string) => countDisputeLines(count, reason));
  let rejectionReasons = $derived(
    applicableReasons(COUNT_REJECTION_REASONS, COUNT_PROPOSAL_MEASURES, rejectionLinesFor),
  );
  const action = new ActionState();
  const opensRejection = () => data.startRejecting;
  let isRejecting = $state(opensRejection());

  function confirm() {
    void action.run({
      method: 'POST',
      path: `/counts/${count.id}/confirm`,
      success: 'Hitung Sisa dikonfirmasi sesuai.',
    });
  }
</script>

<svelte:head>
  <title>Hitung Sisa {count.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Hitung Sisa {count.consignor_name} di {count.store_name}</h1>
<p class="mt-1 text-tinta-redup">
  {COUNT_STATUS[count.status]}{#if count.deemed_at}, dianggap sesuai pada {formatDate(
      count.deemed_at,
    )}{/if}
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <LembarNota number={count.number} date={formatDate(count.occurred_at)} label="Lembar Hitung Sisa">
    {#snippet stamp()}
      {#if mark}<Cap
          text={mark.text}
          label="Status {COUNT_STATUS[count.status]}"
          color={mark.color}
        />{/if}
    {/snippet}
    <table class="w-full">
      <caption class="sr-only">Rincian Hitung Sisa</caption>
      <thead>
        <tr class="text-left text-[13px] text-tinta-redup">
          <th scope="col" class="py-1 font-semibold">Barang</th>
          <th scope="col" class="py-1 pl-3 text-right font-semibold">Stok</th>
          <th scope="col" class="py-1 pl-3 text-right font-semibold">Sisa</th>
          <th scope="col" class="py-1 pl-3 text-right font-semibold">Terjual</th>
        </tr>
      </thead>
      <tbody>
        {#each count.lines as line (line.product_id)}
          <tr>
            <td class="py-1">
              {line.product_name}
              {#if line.returned_qty > 0}<span class="block text-[13px] text-tinta-redup"
                  >Kembali {line.returned_qty}, {RETURN_REASONS[line.return_reason] ??
                    line.return_reason}</span
                >{/if}
            </td>
            <td class="py-1 pl-3 text-right">{line.recorded_qty}</td>
            <td class="py-1 pl-3 text-right">{line.remaining_qty}</td>
            <td class="py-1 pl-3 text-right">{line.sold_qty}</td>
          </tr>
        {/each}
      </tbody>
    </table>
    <div class="mt-3 border-t-[1.5px] border-dashed border-garis-tipis pt-3">
      <p class="flex justify-between">
        <span>Omzet</span><span>{formatRupiah(count.gross_amount)}</span>
      </p>
      <p class="flex justify-between">
        <span>Untung toko</span><span>{formatRupiah(count.store_amount)}</span>
      </p>
      <p class="flex justify-between font-semibold">
        <span>Harus setor</span><span>{formatRupiah(count.consignor_amount)}</span>
      </p>
    </div>
  </LembarNota>
  <section
    aria-labelledby="aksi-hitung"
    class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
  >
    <h2 id="aksi-hitung" class="text-judul-kartu font-bold">Tindakan</h2>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    {#if count.settlement_id}
      <Tombol href="/app/setoran/{count.settlement_id}"
        >Buka Setoran {count.settlement_number}</Tombol
      >
    {/if}
    {#if count.can_decide && !isRejecting}
      <Tombol variant="setuju" isBusy={action.isBusy} onclick={confirm}>Sesuai</Tombol>
      <Tombol variant="tolak" onclick={() => (isRejecting = true)}>Tolak hitungan</Tombol>
    {:else if isRejecting && count.can_decide}
      <FormPenolakan
        path="/counts/{count.id}/reject"
        documentNumber={count.number}
        timezone={count.store_timezone}
        reasons={rejectionReasons}
        measures={COUNT_PROPOSAL_MEASURES}
        linesFor={rejectionLinesFor}
        onCancel={() => (isRejecting = false)}
      />
    {:else if !count.settlement_id}
      <p class="text-kecil text-tinta-redup">Tidak ada tindakan untuk Anda saat ini.</p>
    {/if}
  </section>
</div>

{#if data.disputes.length > 0}
  <section aria-labelledby="sanggahan-hitung" class="mt-6">
    <h2 id="sanggahan-hitung" class="text-judul-kartu font-bold">Sanggahan atas hitungan ini</h2>
    <div class="mt-3"><DaftarSanggahan disputes={data.disputes} /></div>
  </section>
{/if}
