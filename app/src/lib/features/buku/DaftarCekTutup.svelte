<script lang="ts">
  import Chip from '#lib/ui/Chip.svelte';
  import { CHIP_LABEL, CHIP_TONE } from './labels-laporan';
  import { checkChip, checkLabel } from './periode';
  import type { ClosingCheck } from './types-laporan';

  interface Props {
    checks: ClosingCheck[];
    monthLabel: string;
  }

  let { checks, monthLabel }: Props = $props();
</script>

<section aria-labelledby="daftar-periksa">
  <h2 id="daftar-periksa" class="text-judul-kartu font-bold">Daftar periksa {monthLabel}</h2>
  <ul class="mt-2 flex flex-col divide-y divide-garis-tipis">
    {#each checks as check (check.code)}
      {@const chip = checkChip(check)}
      <li class="flex items-start justify-between gap-3 py-3">
        <span>{checkLabel(check)}</span>
        <Chip label={CHIP_LABEL[chip]} tone={CHIP_TONE[chip]} />
      </li>
    {/each}
  </ul>
</section>
