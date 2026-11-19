<script lang="ts">
  import { COMPARE_HEADERS } from './labels-keuangan';
  import { cashFlowLines } from './lembar-keuangan';
  import TabelKeuangan from './TabelKeuangan.svelte';
  import type { CashFlow } from './types-laporan';

  interface Props {
    flow: CashFlow;
    previous: CashFlow | null;
    caption: string;
  }

  let { flow, previous, caption }: Props = $props();
</script>

<TabelKeuangan
  title="Laporan Arus Kas"
  {caption}
  icon="dompet"
  lines={cashFlowLines(flow, previous)}
  headers={{
    current: COMPARE_HEADERS.current,
    previous: previous === null ? null : COMPARE_HEADERS.previous,
  }}
/>
