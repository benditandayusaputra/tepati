<script lang="ts">
  import { formatValue, tableOf, type ReportSheet } from '#lib/domain/laporan.ts';

  interface Props {
    report: ReportSheet;
  }

  let { report }: Props = $props();

  const CELL = 'border border-garis-tipis px-2 py-1';

  function alignOf(isNumeric: boolean | undefined): string {
    return isNumeric ? 'text-right angka' : 'text-left';
  }
</script>

<div class="hidden print:block">
  <h2 class="text-judul font-extrabold">{report.title}</h2>
  <p>{report.subtitle}</p>
  <p>{report.lead}</p>
  <dl class="mt-3 grid grid-cols-3 gap-2 text-kecil">
    {#each report.kpis as kpi (kpi.key)}
      <div>
        <dt>{kpi.label}</dt>
        <dd class="font-bold angka">{formatValue(kpi.value, kpi.kind)}</dd>
        {#if kpi.caption}<dd>{kpi.caption}</dd>{/if}
      </div>
    {/each}
  </dl>
  {#each report.blocks as block (block.key)}
    {@const table = tableOf(block)}
    {@const total = block.total ? tableOf({ ...block, rows: [block.total] }).rows[0] : undefined}
    <table class="mt-4 w-full border-collapse text-kecil">
      <caption class="text-left font-bold">{block.title}</caption>
      <thead>
        <tr>
          {#each table.columns as column (column.key)}
            <th scope="col" class="{CELL} {alignOf(column.isNumeric)}">{column.label}</th>
          {/each}
        </tr>
      </thead>
      <tbody>
        {#each table.rows as row (row.key)}
          <tr>
            {#each table.columns as column (column.key)}
              <td class="{CELL} {alignOf(column.isNumeric)}">{row.cells[column.key]}</td>
            {/each}
          </tr>
        {/each}
      </tbody>
      {#if total}
        <tfoot class="font-bold">
          <tr>
            {#each table.columns as column (column.key)}
              <td class="{CELL} {alignOf(column.isNumeric)}">{total.cells[column.key]}</td>
            {/each}
          </tr>
        </tfoot>
      {/if}
    </table>
  {/each}
</div>
