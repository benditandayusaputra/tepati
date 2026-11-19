<script lang="ts">
  import type { HTMLTextareaAttributes } from 'svelte/elements';

  interface Props extends HTMLTextareaAttributes {
    label: string;
    name: string;
    error?: string;
    hint?: string;
  }

  let { label, name, error, hint, value = $bindable(), ...rest }: Props = $props();
  const id = $props.id();
  let describedBy = $derived(
    [hint ? `${id}-petunjuk` : '', error ? `${id}-galat` : ''].filter(Boolean).join(' ') ||
      undefined,
  );
</script>

<div class="flex flex-col gap-1.5">
  <label for={id} class="text-kecil font-semibold">{label}</label>
  <textarea
    {id}
    {name}
    bind:value
    rows="3"
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={describedBy}
    class="rounded-kontrol border-[1.5px] bg-lembar px-3.5 py-2.5 text-isi text-tinta disabled:border-garis-tipis disabled:bg-kanvas disabled:opacity-100 {error
      ? 'border-cap-merah'
      : 'border-garis-isian'}"
    {...rest}></textarea>
  {#if hint}
    <p id="{id}-petunjuk" class="text-[13px] leading-[18px] text-tinta-redup">{hint}</p>
  {/if}
  {#if error}
    <p id="{id}-galat" class="text-[13px] leading-[18px] font-semibold text-cap-merah">{error}</p>
  {/if}
</div>
