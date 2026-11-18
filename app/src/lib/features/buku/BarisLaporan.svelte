<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import type { ReportRow } from './types';

  interface Props {
    rows: ReportRow[];
    total?: { label: string; amount: number };
  }

  let { rows, total }: Props = $props();
</script>

<dl class="flex flex-col gap-1 text-kecil">
  {#each rows as row (row.code + row.name)}
    <div class="flex justify-between gap-3">
      <dt>{row.name}</dt>
      <dd class="font-mono whitespace-nowrap">{formatRupiah(row.amount)}</dd>
    </div>
  {/each}
  {#if total}
    <div class="flex justify-between gap-3 border-t border-garis-tipis pt-1 font-bold">
      <dt>{total.label}</dt>
      <dd class="font-mono whitespace-nowrap">{formatRupiah(total.amount)}</dd>
    </div>
  {/if}
</dl>
