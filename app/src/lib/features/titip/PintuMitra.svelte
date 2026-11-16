<script lang="ts">
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PartnershipSummary } from './types';

  interface Props {
    partnerships: PartnershipSummary[];
    primaryLabel: string;
    primaryPath: string;
  }

  let { partnerships, primaryLabel, primaryPath }: Props = $props();
  let active = $derived(
    partnerships.filter(
      (partnership) => partnership.status === 'ACTIVE' || partnership.status === 'ENDING',
    ),
  );
</script>

{#if active.length === 0}
  <p class="rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada mitra aktif.</p>
{:else}
  <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each active as partnership (partnership.id)}
      <li class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-lembar">
        <div class="flex items-center gap-3">
          <IkonTile name="mitra" />
          <span class="flex flex-col">
            <a href="/app/mitra/{partnership.id}" class="font-bold">{partnership.partner_name}</a>
            <span class="text-kecil text-tinta-redup">Stok {partnership.stock_units} unit</span>
          </span>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <Tombol
            href="{primaryPath}?mitra={partnership.id}"
            disabled={partnership.status === 'ENDING'}>{primaryLabel}</Tombol
          >
          <Tombol href="/app/hitung/baru?mitra={partnership.id}" variant="garis">Hitung Sisa</Tombol
          >
        </div>
      </li>
    {/each}
  </ul>
{/if}
