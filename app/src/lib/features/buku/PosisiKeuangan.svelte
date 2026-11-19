<script lang="ts">
  import { COMPARE_HEADERS } from './labels-keuangan';
  import { positionLines } from './lembar-keuangan';
  import TabelKeuangan from './TabelKeuangan.svelte';
  import type { Statements } from './types';

  interface Props {
    position: Statements['position'];
    previous: Statements['position'] | null;
    caption: string;
  }

  let { position, previous, caption }: Props = $props();
  let isBalanced = $derived(position.total_assets === position.total_liabilities_equity);
</script>

<TabelKeuangan
  title="Laporan Posisi Keuangan"
  {caption}
  icon="pembukuan"
  lines={positionLines(position, previous)}
  headers={{
    current: COMPARE_HEADERS.currentEnd,
    previous: previous === null ? null : COMPARE_HEADERS.previousEnd,
  }}
>
  <p class="text-kecil font-semibold {isBalanced ? 'text-cap-hijau' : 'text-cap-merah'}">
    {isBalanced
      ? 'Seimbang: aset sama dengan liabilitas ditambah ekuitas.'
      : 'Posisi keuangan tidak seimbang.'}
  </p>
</TabelKeuangan>
