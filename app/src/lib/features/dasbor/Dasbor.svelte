<script lang="ts">
  import type { TaskInbox } from '#lib/features/titip/records.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import BagianTugas from './BagianTugas.svelte';
  import DasborJastiper from './DasborJastiper.svelte';
  import DasborPemesan from './DasborPemesan.svelte';
  import DasborUsaha from './DasborUsaha.svelte';
  import KerangkaDasbor from './KerangkaDasbor.svelte';
  import { LABELS } from './labels';
  import type { Home } from './types';

  interface Props {
    home: Promise<Home>;
    inbox: TaskInbox;
  }

  let { home, inbox }: Props = $props();
</script>

{#snippet fallback()}
  <div class="desktop:col-start-1 desktop:row-start-2">
    <KeadaanKosong icon="grafik" message={LABELS.unavailable} />
  </div>
{/snippet}

{#snippet branch(resolved: Home)}
  {#if resolved.kind === 'usaha' && resolved.dashboard}
    <DasborUsaha
      dashboard={resolved.dashboard}
      plans={resolved.plans}
      partnerships={resolved.partnerships}
    />
  {:else if resolved.kind === 'jastiper' && resolved.dashboard}
    <DasborJastiper dashboard={resolved.dashboard} />
  {:else if resolved.kind === 'pemesan'}
    <DasborPemesan dashboard={resolved.dashboard} sessions={resolved.sessions} />
  {:else}
    {@render fallback()}
  {/if}
{/snippet}

<div
  class="mt-5 grid grid-cols-[minmax(0,1fr)] gap-5 laptop:gap-6 desktop:grid-cols-[minmax(0,7fr)_minmax(0,5fr)]"
>
  <div class="desktop:col-start-2 desktop:row-start-2"><BagianTugas {inbox} /></div>
  {#await home}
    <KerangkaDasbor />
  {:then resolved}
    {@render branch(resolved)}
  {:catch}
    {@render fallback()}
  {/await}
</div>
