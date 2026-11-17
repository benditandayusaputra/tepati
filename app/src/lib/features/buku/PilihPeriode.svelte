<script lang="ts">
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PeriodRange } from './period';

  interface Props {
    period: PeriodRange;
  }

  let { period }: Props = $props();
</script>

<form method="GET" class="mt-4 flex flex-wrap items-end gap-3">
  <Isian label="Dari" name="dari" type="date" value={period.from} />
  <Isian label="Sampai" name="sampai" type="date" value={period.to} />
  <Tombol type="submit" variant="garis">Tampilkan</Tombol>
</form>
