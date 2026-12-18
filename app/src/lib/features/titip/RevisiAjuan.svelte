<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import type { Revision } from './types';

  interface Props {
    revision: Revision;
  }

  let { revision }: Props = $props();

  const TERM_LABELS: Record<string, string> = {
    settlement_schedule: 'Jadwal setor',
    payment_term_days: 'Tempo bayar',
    count_rhythm: 'Irama hitung',
    standing_schedule: 'Jadwal antar tetap',
    notice_cutoff: 'Batas pemberitahuan tutup',
    failed_delivery_fee: 'Biaya antar gagal',
    note: 'Catatan',
  };
</script>

<article class="rounded-kartu bg-lembar p-4 shadow-lembar">
  <h3 class="font-bold">Revisi {revision.no} oleh {revision.author_name}</h3>
  <p class="text-kecil text-tinta-redup">{formatDate(revision.created_at)}</p>
  {#if revision.message}
    <p class="mt-2 text-kecil">"{revision.message}"</p>
  {/if}
  <table class="mt-3 w-full text-kecil">
    <caption class="sr-only">Produk revisi {revision.no}</caption>
    <thead>
      <tr class="text-left text-tinta-redup">
        <th scope="col" class="py-1 pr-3 font-semibold">Produk</th>
        <th scope="col" class="py-1 pr-3 font-semibold">Syarat</th>
        <th scope="col" class="py-1 text-right font-semibold">Hak penitip per unit</th>
      </tr>
    </thead>
    <tbody>
      {#each revision.items as item (item.product_id)}
        {@const isChanged = item.changed_fields.length > 0 || item.is_new}
        <tr class={isChanged ? 'bg-salinan-jastip' : ''}>
          <td class="py-1.5 pr-3">
            {item.product_name}
            {#if isChanged}<span class="ml-1 text-[12px] font-bold text-cap-kuning">Berubah</span
              >{/if}
          </td>
          <td class="py-1.5 pr-3">{formatRupiah(item.retail_price)}, {item.model_label}</td>
          <td class="py-1.5 text-right angka">{formatRupiah(item.consignor_per_unit)}</td>
        </tr>
      {/each}
    </tbody>
  </table>
  {#if revision.changed_terms.length > 0}
    <p class="mt-2 text-kecil font-semibold text-cap-kuning">
      Syarat berubah: {revision.changed_terms
        .map((field) => TERM_LABELS[field] ?? field)
        .join(', ')}
    </p>
  {/if}
</article>
