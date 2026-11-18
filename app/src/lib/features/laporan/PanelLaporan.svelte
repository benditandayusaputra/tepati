<script lang="ts">
  import { workbookOf, type ReportSheet } from '#lib/domain/laporan.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import TombolExcel from '#lib/ui/TombolExcel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Snippet } from 'svelte';
  import DaftarKpi from './DaftarKpi.svelte';
  import { LABELS } from './labels';
  import LembarCetak from './LembarCetak.svelte';
  import TabelLaporan from './TabelLaporan.svelte';

  interface Props {
    report: ReportSheet;
    fileName: string;
    chart?: Snippet;
    controls?: Snippet;
    aside?: Snippet;
  }

  let { report, fileName, chart, controls, aside }: Props = $props();

  const id = $props.id();
  const ICON_SIZE = 18;
</script>

<section aria-labelledby="{id}-judul" class="flex flex-col gap-5">
  <div class="flex flex-col gap-5 print:hidden">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0">
        <h2 id="{id}-judul" class="text-judul-kartu font-bold">{report.title}</h2>
        <p class="text-kecil text-tinta-redup">{report.subtitle}</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <TombolExcel {fileName} build={() => workbookOf(report)} />
        <Tombol variant="garis" onclick={() => window.print()}>
          <Ikon name="laporan" size={ICON_SIZE} />
          {LABELS.print}
        </Tombol>
      </div>
    </header>
    <p class="text-isi">{report.lead}</p>
    <DaftarKpi items={report.kpis} />
    {@render chart?.()}
    {@render controls?.()}
    <div class="grid grid-cols-[minmax(0,1fr)] gap-5 desktop:grid-cols-2">
      {#each report.blocks as block (block.key)}
        <TabelLaporan {block} />
      {/each}
      {@render aside?.()}
    </div>
  </div>
  <LembarCetak {report} />
</section>
