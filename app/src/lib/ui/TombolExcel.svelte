<script lang="ts">
  import type { Workbook } from '#lib/domain/xlsx.ts';
  import Ikon from './Ikon.svelte';
  import Tombol from './Tombol.svelte';
  import { downloadXlsx } from './unduh';

  interface Props {
    fileName: string;
    build: () => Workbook;
    label?: string;
  }

  let { fileName, build, label = 'Unduh Excel' }: Props = $props();
</script>

<Tombol variant="garis" onclick={() => downloadXlsx(fileName, build())}>
  <Ikon name="unduh" size={18} />
  {label}
</Tombol>
