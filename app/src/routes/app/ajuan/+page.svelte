<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { PROPOSAL_STATUS } from '#lib/features/titip/labels.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Ajuan: Tepati</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-judul font-extrabold">Ajuan kerja sama</h1>
  <Tombol href="/cari/toko" variant="garis">Cari toko</Tombol>
</div>

{#if data.proposals.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada ajuan.</p>
{:else}
  <ul class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each data.proposals as proposal (proposal.id)}
      <li>
        <a
          href="/app/ajuan/{proposal.id}"
          class="flex min-h-11 items-center gap-4 rounded-kartu bg-lembar p-4 no-underline shadow-lembar hover:outline-2"
        >
          <IkonTile name="perjanjian" />
          <span class="flex min-w-0 flex-col">
            <span class="font-bold">{proposal.other_name}</span>
            <span class="font-mono text-kecil">{proposal.number}</span>
            <span class="text-kecil text-tinta-redup">
              {PROPOSAL_STATUS[proposal.status]}{proposal.is_my_turn ? ', giliran Anda' : ''}, {formatDate(
                proposal.updated_at,
              )}
            </span>
          </span>
        </a>
      </li>
    {/each}
  </ul>
{/if}
