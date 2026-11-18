<script lang="ts">
  import { page } from '$app/state';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { LABELS } from './labels';
  import { keptParams } from './range';

  interface Props {
    value: string;
  }

  let { value }: Props = $props();
</script>

<form
  method="GET"
  class="flex flex-wrap items-start gap-3 print:hidden"
  data-sveltekit-noscroll
  data-sveltekit-keepfocus
>
  <input type="hidden" name="tab" value="harian" />
  {#each keptParams(page.url, ['rentang', 'dari', 'sampai']) as [name, kept] (name)}
    <input type="hidden" {name} value={kept} />
  {/each}
  <Isian type="date" name="tanggal" label={LABELS.day} hint={LABELS.dayHint} {value} />
  <Tombol type="submit" variant="garis" class="mt-6.5">{LABELS.show}</Tombol>
</form>
