<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    name: string;
    error?: string;
    value?: string;
    checked?: boolean;
    children: Snippet;
  }

  let { name, error, value, checked, children }: Props = $props();
  const id = $props.id();
</script>

<div class="flex flex-col gap-1">
  <label for={id} class="flex min-h-11 items-start gap-3 text-kecil font-normal">
    <input
      {id}
      {name}
      {value}
      {checked}
      type="checkbox"
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={error ? `${id}-galat` : undefined}
      class="mt-0.5 size-5 flex-none accent-karbon"
    />
    <span>{@render children()}</span>
  </label>
  {#if error}
    <p id="{id}-galat" class="text-[13px] leading-[18px] font-semibold text-cap-merah">{error}</p>
  {/if}
</div>
