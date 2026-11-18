<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { RHYTHM_LABELS, scheduleLabel } from './labels';
  import type { AgreementVersion } from './types';

  interface Props {
    agreements: AgreementVersion[];
  }

  let { agreements }: Props = $props();
</script>

<div class="flex flex-col gap-4">
  {#each agreements as agreement (agreement.id)}
    <section
      class="rounded-kartu bg-lembar p-5 shadow-lembar"
      aria-label="Kesepakatan versi {agreement.version}"
    >
      <h2 class="text-judul-kartu font-bold">
        Versi {agreement.version}{agreement.status === 'ACTIVE' ? ', berlaku' : ', digantikan'}
      </h2>
      <p class="text-kecil text-tinta-redup">
        Sejak {formatDate(agreement.created_at)}
        {#if agreement.document_id}
          dari <a href="/app/dokumen/{agreement.document_id}" class="font-mono"
            >{agreement.document_number}</a
          >
        {/if}
      </p>
      <dl class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-x-6 gap-y-1 text-kecil tablet:grid-cols-2">
        <div>
          <dt class="inline font-semibold">Jadwal setor:</dt>
          <dd class="inline">
            {scheduleLabel(agreement.settlement_schedule, agreement.settlement_cutoff_minute)},
            tempo {agreement.payment_term_days} hari
          </dd>
        </div>
        <div>
          <dt class="inline font-semibold">Irama hitung:</dt>
          <dd class="inline">{RHYTHM_LABELS[agreement.count_rhythm]}</dd>
        </div>
        <div>
          <dt class="inline font-semibold">Batas kabar tutup:</dt>
          <dd class="inline">{agreement.cutoff_label}</dd>
        </div>
        <div>
          <dt class="inline font-semibold">Biaya antar gagal:</dt>
          <dd class="inline">{agreement.failed_delivery_fee_label}</dd>
        </div>
        {#if agreement.standing_label}
          <div>
            <dt class="inline font-semibold">Antar tetap:</dt>
            <dd class="inline">{agreement.standing_label}</dd>
          </div>
        {/if}
      </dl>
      <table class="mt-4 w-full text-kecil">
        <caption class="sr-only">Produk kesepakatan versi {agreement.version}</caption>
        <thead>
          <tr class="text-left text-tinta-redup">
            <th scope="col" class="py-1 font-semibold">Produk</th>
            <th scope="col" class="py-1 font-semibold">Harga jual</th>
            <th scope="col" class="py-1 text-right font-semibold">Hak penitip</th>
            <th scope="col" class="py-1 text-right font-semibold">Untung toko</th>
          </tr>
        </thead>
        <tbody>
          {#each agreement.lines as line (line.product_id)}
            <tr>
              <td class="py-1.5"
                >{line.product_name} <span class="text-tinta-redup">({line.model_label})</span></td
              >
              <td class="py-1.5 angka">{formatRupiah(line.retail_price)}</td>
              <td class="py-1.5 text-right angka">{formatRupiah(line.consignor_per_unit)}</td>
              <td class="py-1.5 text-right angka">{formatRupiah(line.store_per_unit)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </section>
  {/each}
</div>
