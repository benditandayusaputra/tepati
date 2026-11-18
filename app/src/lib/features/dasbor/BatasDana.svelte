<script lang="ts">
  import type { DonutSlice } from '#lib/domain/grafik.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import GrafikDonat from '#lib/ui/GrafikDonat.svelte';
  import { LABELS, TIER_NEXT, tierLabel } from './labels';
  import type { JastiperSummary } from './types';

  interface Props {
    summary: JastiperSummary;
  }

  let { summary }: Props = $props();

  let left = $derived(Math.max(0, summary.trust_limit - summary.trust_held));
  let slices: DonutSlice[] = $derived([
    {
      key: 'dipakai',
      label: LABELS.trustHeld,
      value: summary.trust_held,
      valueLabel: formatRupiah(summary.trust_held),
      tone: 'karbon',
    },
    {
      key: 'sisa',
      label: LABELS.trustLeft,
      value: left,
      valueLabel: formatRupiah(left),
      tone: 'lembut',
    },
  ]);
</script>

<div class="flex flex-col gap-4">
  <GrafikDonat
    title={LABELS.trustTitle}
    {slices}
    totalLabel={LABELS.trustTotal}
    totalValue={formatRupiah(summary.trust_limit)}
    labelHeader={LABELS.trustKind}
    valueHeader={LABELS.amountHeader}
    emptyMessage={LABELS.emptyTrust}
  />
  <div class="rounded-kartu bg-lembar p-4">
    <h3 class="text-isi font-bold">{tierLabel(summary.tier)}</h3>
    <p class="mt-1 text-kecil text-tinta-redup">{TIER_NEXT[summary.tier] ?? ''}</p>
    {#if summary.is_frozen}
      <p class="mt-2 font-semibold text-cap-merah">{LABELS.frozen}</p>
    {/if}
  </div>
</div>
