<script lang="ts">
  import { formatValue, type ReportKpi } from '#lib/domain/laporan.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';

  interface Props {
    items: ReportKpi[];
  }

  let { items }: Props = $props();

  const THREE_ACROSS = 3;
  const GRID_THREE = 'tablet:grid-cols-3';
  const GRID_FOUR = 'desktop:grid-cols-4';

  let isThreeAcross = $derived(items.length % THREE_ACROSS === 0);
</script>

<dl class="grid grid-cols-2 gap-2.5 {isThreeAcross ? GRID_THREE : GRID_FOUR}">
  {#each items as item (item.key)}
    <KartuKpi
      label={item.label}
      value={formatValue(item.value, item.kind)}
      caption={item.caption || undefined}
      tone={item.tone}
    />
  {/each}
</dl>
