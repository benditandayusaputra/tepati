<script lang="ts">
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Option {
    key: string;
    label: string;
  }

  interface Props {
    label: string;
    options: Option[];
    selected: string;
  }

  let { label, options, selected = $bindable() }: Props = $props();

  const id = $props.id();
</script>

<div role="group" aria-labelledby="{id}-label" class="flex flex-wrap items-center gap-x-2 gap-y-1">
  <span id="{id}-label" class="text-kecil text-tinta-redup">{label}</span>
  <div class="flex flex-wrap gap-1">
    {#each options as option (option.key)}
      <Tombol
        variant={option.key === selected ? 'utama' : 'garis'}
        aria-pressed={option.key === selected}
        onclick={() => (selected = option.key)}
      >
        {option.label}
      </Tombol>
    {/each}
  </div>
</div>
