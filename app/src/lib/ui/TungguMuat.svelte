<script lang="ts" generics="T">
  import { invalidateAll } from '$app/navigation';
  import type { Snippet } from 'svelte';
  import KeadaanKosong from './KeadaanKosong.svelte';
  import Kerangka from './Kerangka.svelte';
  import Tombol from './Tombol.svelte';
  import type { SkeletonShape } from './types';

  interface Props {
    data: Promise<T>;
    label: string;
    shape?: SkeletonShape;
    children: Snippet<[T]>;
  }

  let { data, label, shape = 'baris', children }: Props = $props();

  const LINES = 3;
  const FAILED = 'Data belum bisa dimuat. Periksa koneksi lalu coba lagi.';
  const RETRY = 'Coba lagi';
</script>

{#await data}
  <Kerangka {shape} {label} lines={LINES} />
{:then value}
  {@render children(value)}
{:catch}
  <KeadaanKosong icon="kotak" message={FAILED}>
    <Tombol variant="garis" onclick={() => invalidateAll()}>{RETRY}</Tombol>
  </KeadaanKosong>
{/await}
