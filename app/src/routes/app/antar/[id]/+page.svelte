<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import AksiRencana from '#lib/features/antar/AksiRencana.svelte';
  import { PLAN_STATUS } from '#lib/features/antar/labels.ts';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let plan = $derived(data.plan);
  let zone = $derived(plan.store_timezone);
</script>

<svelte:head>
  <title>Rencana antar {plan.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">
  Rencana antar {plan.consignor_name} ke {plan.store_name}
</h1>
<p class="mt-1 text-tinta-redup">
  <span class="font-mono">{plan.number}</span>, {PLAN_STATUS[plan.status] ?? plan.status}
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <section aria-labelledby="rincian-rencana" class="rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="rincian-rencana" class="text-judul-kartu font-bold">Rincian</h2>
    <dl class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-2 text-kecil tablet:grid-cols-2">
      <dt class="font-semibold">Jendela antar</dt>
      <dd>
        {formatDateTimeInZone(plan.window_start, zone)} sampai {formatDateTimeInZone(
          plan.window_end,
          zone,
        )}
      </dd>
      {#if plan.proposed_start && plan.proposed_end}
        <dt class="font-semibold">Usulan toko</dt>
        <dd>
          {formatDateTimeInZone(plan.proposed_start, zone)} sampai {formatDateTimeInZone(
            plan.proposed_end,
            zone,
          )}
        </dd>
      {/if}
      {#if plan.answer_by && plan.status === 'REQUESTED'}
        <dt class="font-semibold">Batas jawab toko</dt>
        <dd>{formatDateTimeInZone(plan.answer_by, zone)}</dd>
      {/if}
      {#if plan.expected_items}
        <dt class="font-semibold">Perkiraan barang</dt>
        <dd>{plan.expected_items}</dd>
      {/if}
      {#if plan.decline_reason || plan.cancel_reason}
        <dt class="font-semibold">Alasan</dt>
        <dd>{plan.decline_reason || plan.cancel_reason}</dd>
      {/if}
      {#if plan.is_short_notice}
        <dt class="font-semibold">Catatan</dt>
        <dd>Dibatalkan kurang dari 2 jam sebelum jendela</dd>
      {/if}
    </dl>
    {#if plan.drop_id}
      <a href="/app/titipan/{plan.drop_id}" class="mt-3 inline-block underline">Lihat Surat Jalan</a
      >
    {/if}
  </section>
  <AksiRencana {plan} />
</div>
