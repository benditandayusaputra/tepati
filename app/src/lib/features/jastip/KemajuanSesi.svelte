<script lang="ts">
  import { percentOf } from '#lib/domain/grafik.ts';
  import { LABELS, progressLabel } from '#lib/features/dasbor/labels.ts';
  import type { SessionProgress } from '#lib/features/dasbor/types.ts';

  interface Props {
    session: SessionProgress;
  }

  let { session }: Props = $props();
</script>

{#snippet bar(percent: number)}
  <div class="h-2 rounded-cap bg-karbon-lembut" aria-hidden="true">
    <div class="h-2 rounded-cap bg-karbon" style:width="{percent}%"></div>
  </div>
{/snippet}

<p class="text-kecil angka">
  {progressLabel(session.orders, session.order_quota, LABELS.orderNoun)}
</p>
{@render bar(percentOf(session.orders, session.order_quota))}
<p class="text-kecil angka">
  {progressLabel(session.units_bought, session.units_ordered, LABELS.boughtNoun)}
</p>
{@render bar(percentOf(session.units_bought, session.units_ordered))}
