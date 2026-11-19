<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import DaftarSanggahan from '#lib/features/sanggahan/DaftarSanggahan.svelte';
  import AksiTitipan from '#lib/features/titip/AksiTitipan.svelte';
  import FotoBerdampingan from '#lib/features/titip/FotoBerdampingan.svelte';
  import { CONDITION_LABELS, DROP_STATUS, stampOf } from '#lib/features/titip/labels.ts';
  import LogPerjalanan from '#lib/features/titip/LogPerjalanan.svelte';
  import Cap from '#lib/ui/Cap.svelte';
  import LembarNota from '#lib/ui/LembarNota.svelte';
  import TombolKembali from '#lib/ui/TombolKembali.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let drop = $derived(data.drop);
  let title = $derived(drop.recorder_side === 'CONSIGNOR' ? 'Surat Jalan' : 'Titipan Masuk');
  let mark = $derived(stampOf(drop.status));
</script>

<svelte:head>
  <title>{title} {drop.number}: Tepati</title>
</svelte:head>

<div class="flex items-start gap-2">
  <TombolKembali fallbackHref="/app/titipan" />
  <h1 class="pt-1.5 text-judul font-extrabold">
    {title}
    {drop.consignor_name} ke {drop.store_name}
  </h1>
</div>
<p class="mt-1 text-tinta-redup">
  {DROP_STATUS[drop.status]}
  {#if drop.deemed_at}, dianggap sesuai pada {formatDateTimeInZone(
      drop.deemed_at,
      drop.store_timezone,
    )}{/if}
</p>
{#if drop.confirm_method === 'IN_PERSON' && drop.confirmed_at}
  <p class="mt-1 font-semibold text-cap-hijau">
    Dikonfirmasi langsung oleh {drop.confirmed_by_name} pada {formatDateTimeInZone(
      drop.confirmed_at,
      drop.store_timezone,
    )}
  </p>
{/if}
<p class="mt-1 text-kecil text-tinta-redup">
  Dicatat {formatDateTimeInZone(drop.occurred_at, drop.store_timezone)}, diterima server {formatDateTimeInZone(
    drop.received_at,
    drop.store_timezone,
  )}
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <div class="flex flex-col gap-6">
    <LembarNota number={drop.number} date={formatDate(drop.occurred_at)} label="Lembar {title}">
      {#snippet stamp()}
        {#if mark}<Cap
            text={mark.text}
            label="Status {DROP_STATUS[drop.status]}"
            color={mark.color}
          />{/if}
      {/snippet}
      <table class="w-full">
        <caption class="sr-only">Barang {drop.number}</caption>
        <thead>
          <tr class="text-left text-[13px] text-tinta-redup">
            <th scope="col" class="py-1 font-semibold">Barang</th>
            <th scope="col" class="py-1 text-right font-semibold">Dikirim</th>
            <th scope="col" class="py-1 text-right font-semibold">Diterima</th>
          </tr>
        </thead>
        <tbody>
          {#each drop.items as item (item.product_id)}
            <tr>
              <td class="py-1">
                {item.product_name}
                {#if item.condition && item.condition !== 'GOOD'}<span
                    class="text-[13px] text-cap-merah">, {CONDITION_LABELS[item.condition]}</span
                  >{/if}
              </td>
              <td class="py-1 text-right">{item.qty_declared}</td>
              <td class="py-1 text-right">{item.qty_received ?? '-'}</td>
            </tr>
          {/each}
        </tbody>
      </table>
      {#if drop.delivery_method === 'COURIER' && drop.courier.name}
        <p class="mt-3 text-[13px] text-tinta-redup">
          Kurir {drop.courier.name}
          {drop.courier.service}
          {drop.courier.ref}
        </p>
      {/if}
    </LembarNota>
    <FotoBerdampingan
      evidence={drop.evidence}
      timezone={drop.store_timezone}
      storeName={drop.store_name}
    />
  </div>
  <div class="flex flex-col gap-6">
    <AksiTitipan {drop} />
    {#if data.disputes.length > 0}
      <section aria-labelledby="sanggahan-titipan">
        <h2 id="sanggahan-titipan" class="text-judul-kartu font-bold">Sanggahan</h2>
        <div class="mt-3"><DaftarSanggahan disputes={data.disputes} /></div>
      </section>
    {/if}
    <LogPerjalanan events={drop.events} timezone={drop.store_timezone} />
  </div>
</div>
