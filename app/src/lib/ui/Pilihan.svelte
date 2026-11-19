<script lang="ts">
  import type { HTMLSelectAttributes } from 'svelte/elements';

  interface Option {
    value: string;
    label: string;
  }

  interface Props extends HTMLSelectAttributes {
    label: string;
    name: string;
    options: Option[];
    placeholder?: string;
    error?: string;
  }

  let { label, name, options, placeholder, error, value = $bindable(), ...rest }: Props = $props();
  const id = $props.id();
</script>

<div class="flex max-w-full min-w-0 flex-col gap-1.5">
  <label for={id} class="text-kecil font-semibold">{label}</label>
  <select
    {id}
    {name}
    bind:value
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={error ? `${id}-galat` : undefined}
    class="min-h-11 max-w-full rounded-kontrol border-[1.5px] bg-lembar px-3 py-2.5 text-isi text-tinta disabled:border-garis-tipis disabled:bg-kanvas disabled:opacity-100 {error
      ? 'border-cap-merah'
      : 'border-garis-isian'}"
    {...rest}
  >
    {#if placeholder}
      <option value="">{placeholder}</option>
    {/if}
    {#each options as option (option.value)}
      <option value={option.value}>{option.label}</option>
    {/each}
  </select>
  {#if error}
    <p id="{id}-galat" class="text-[13px] leading-[18px] font-semibold text-cap-merah">{error}</p>
  {/if}
</div>
