<script lang="ts">
  import type { Role } from '#lib/features/navigasi/roles.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import KartuSaran from './KartuSaran.svelte';
  import { LABELS, moreSaranLabel } from './labels';
  import { adviceOf } from './saran';
  import type { Insight } from './types';

  interface Props {
    insights: Insight[];
    role: Role;
    timezone: string;
    emptyMessage: string;
  }

  let { insights, role, timezone, emptyMessage }: Props = $props();

  const SARAN_SHOWN = 3;
  const id = $props.id();
  let isExpanded = $state(false);
  let shown = $derived(isExpanded ? insights : insights.slice(0, SARAN_SHOWN));
</script>

<section aria-labelledby="{id}-judul" class="flex flex-col gap-3 desktop:col-span-2">
  <h2 id="{id}-judul" class="text-judul-kartu font-bold">{LABELS.saran}</h2>
  {#if insights.length === 0}
    <KeadaanKosong icon="lonceng" message={emptyMessage} />
  {:else}
    <ul
      id="{id}-daftar"
      class="grid grid-cols-[repeat(auto-fit,minmax(min(18rem,100%),1fr))] gap-3"
    >
      {#each shown as insight (`${insight.code}-${insight.subject_id}-${insight.partnership_id}`)}
        <li><KartuSaran advice={adviceOf(insight, role, timezone)} /></li>
      {/each}
    </ul>
    {#if insights.length > SARAN_SHOWN}
      <Tombol
        variant="garis"
        class="self-start"
        aria-expanded={isExpanded}
        aria-controls="{id}-daftar"
        onclick={() => (isExpanded = !isExpanded)}
      >
        {isExpanded ? LABELS.showLess : moreSaranLabel(insights.length)}
      </Tombol>
    {/if}
  {/if}
</section>
