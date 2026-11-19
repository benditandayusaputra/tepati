<script lang="ts">
  import { COMPARE_HEADERS } from './labels-keuangan';
  import { incomeLines } from './lembar-keuangan';
  import TabelKeuangan from './TabelKeuangan.svelte';
  import type { Statements } from './types';

  interface Props {
    income: Statements['income'];
    previous: Statements['income'] | null;
    caption: string;
  }

  let { income, previous, caption }: Props = $props();
</script>

<TabelKeuangan
  title="Laporan Laba Rugi"
  {caption}
  icon="grafik"
  lines={incomeLines(income, previous)}
  headers={{
    current: COMPARE_HEADERS.current,
    previous: previous === null ? null : COMPARE_HEADERS.previous,
  }}
/>
