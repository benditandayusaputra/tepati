<script lang="ts">
  import { batchView } from '#lib/features/daftar/stok.ts';
  import type { EmptyState } from '#lib/features/daftar/types.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Batch } from './types';

  interface Props {
    batches: Batch[];
    partnershipID: string;
    empty: EmptyState;
  }

  let { batches, partnershipID, empty }: Props = $props();
  let view = $derived(batchView(partnershipID));
</script>

{#if batches.length === 0}
  <KeadaanKosong icon={empty.icon} message={empty.message}>
    <Tombol href={empty.action.href}>{empty.action.label}</Tombol>
  </KeadaanKosong>
{:else}
  <div class="rounded-kartu bg-lembar p-4 shadow-lembar">
    <Tabel caption={view.caption} columns={view.columns} rows={batches.map(view.rowOf)} />
  </div>
{/if}
