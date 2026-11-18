<script lang="ts">
  import { rovingIndex } from '#lib/domain/roving.ts';
  import type { Snippet } from 'svelte';

  interface Tab {
    key: string;
    label: string;
  }

  interface Props {
    label: string;
    tabs: Tab[];
    selected?: string;
    panel: Snippet<[string]>;
  }

  let { label, tabs, selected = $bindable(tabs[0]?.key ?? ''), panel }: Props = $props();

  const id = $props.id();
  let buttons: HTMLButtonElement[] = $state([]);

  function onKeydown(event: KeyboardEvent) {
    const current = tabs.findIndex((tab) => tab.key === selected);
    const next = rovingIndex(current, event.key, tabs.length);
    if (next === null) return;
    event.preventDefault();
    selected = tabs[next]?.key ?? selected;
    buttons[next]?.focus();
  }
</script>

<div
  role="tablist"
  aria-label={label}
  tabindex="-1"
  class="flex gap-1 overflow-x-auto rounded-ikon border-[1.5px] border-garis-tipis bg-lembar p-1.5 print:hidden"
  onkeydown={onKeydown}
>
  {#each tabs as tab, index (tab.key)}
    <button
      bind:this={buttons[index]}
      type="button"
      role="tab"
      id="{id}-tab-{tab.key}"
      aria-selected={selected === tab.key}
      aria-controls="{id}-panel"
      tabindex={selected === tab.key ? 0 : -1}
      class="min-h-11 shrink-0 rounded-[9px] px-5 text-[15px] font-bold whitespace-nowrap {selected ===
      tab.key
        ? 'bg-karbon text-putih'
        : 'text-tinta-redup'}"
      onclick={() => (selected = tab.key)}
    >
      {tab.label}
    </button>
  {/each}
</div>
<div id="{id}-panel" role="tabpanel" aria-labelledby="{id}-tab-{selected}" class="mt-4">
  {@render panel(selected)}
</div>
