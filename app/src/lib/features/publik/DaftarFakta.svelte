<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { ProfileFact } from './types';

  let { facts }: { facts: ProfileFact[] } = $props();
</script>

<dl class="flex flex-col gap-3">
  {#each facts as fact (fact.label)}
    <div class="flex flex-col gap-0.5">
      <dt class="flex items-center gap-2 text-kecil text-tinta-redup">
        <Ikon name={fact.icon} size={18} />{fact.label}
      </dt>
      <dd class="pl-[26px] font-semibold">{fact.value}</dd>
    </div>
  {/each}
</dl>
