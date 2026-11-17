<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import type { AccountPanel } from './panel.ts';

  let { panel }: { panel: AccountPanel } = $props();
</script>

<div class="mx-auto flex w-full max-w-[520px] flex-col gap-8">
  <Ilustrasi id={panel.illustration} isDecorative />
  <div>
    <p class="text-[26px] leading-[34px] font-extrabold tracking-[-0.01em]">{panel.title}</p>
    <ul class="mt-6 grid gap-4">
      {#each panel.points as point (point.label)}
        <li class="flex items-center gap-3.5 font-semibold">
          <span
            class="flex size-11 flex-none items-center justify-center rounded-ikon bg-lembar text-karbon"
          >
            <Ikon name={point.icon} size={22} />
          </span>
          {point.label}
        </li>
      {/each}
    </ul>
  </div>
</div>
