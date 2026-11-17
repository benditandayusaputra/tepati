<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { SETTLEMENT_STATUS } from '#lib/features/titip/labels.ts';
  import type { SettlementDetail } from '#lib/features/titip/records.ts';

  interface Props {
    settlement: SettlementDetail;
  }

  const KIND_LABELS: Record<string, string> = {
    REGULAR: 'Setoran',
    REPLACEMENT: 'Setoran pengganti',
    SUPPLEMENTARY: 'Setoran susulan',
    FINAL: 'Setoran akhir',
  };

  let { settlement }: Props = $props();
</script>

{#if settlement.related.length > 0 || settlement.adjustments.length > 0 || settlement.charges.length > 0}
  <section aria-labelledby="setoran-terkait" class="rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="setoran-terkait" class="text-judul-kartu font-bold">Setoran terkait</h2>
    <ul class="mt-2 flex flex-col gap-2 text-kecil">
      {#each settlement.related as related (related.id)}
        <li>
          {related.is_parent ? 'Berasal dari' : (KIND_LABELS[related.kind] ?? related.kind)}
          <a class="font-mono underline" href="/app/setoran/{related.id}">{related.number}</a>,
          {formatRupiah(related.amount_due)}, {SETTLEMENT_STATUS[related.status] ?? related.status}
        </li>
      {/each}
      {#each settlement.charges as charge (charge.source_id)}
        <li>
          Kompensasi antar gagal
          <a class="underline" href="/app/antar/gagal/{charge.source_id}"
            >{formatRupiah(charge.amount)}</a
          >
        </li>
      {/each}
      {#each settlement.adjustments as adjustment (adjustment.dispute_number)}
        <li>
          Penyesuaian dari sanggahan {adjustment.dispute_number}: {formatRupiah(adjustment.amount)}
        </li>
      {/each}
    </ul>
  </section>
{/if}
