<script lang="ts">
  import type { HTMLInputAttributes } from 'svelte/elements';
  import Ikon from './Ikon.svelte';

  interface Props extends HTMLInputAttributes {
    label: string;
    name: string;
    error?: string;
    hint?: string;
  }

  let { label, name, error, hint, type, value = $bindable(), ...rest }: Props = $props();

  const REVEAL_ICON_SIZE = 20;
  const id = $props.id();
  let isRevealed = $state(false);
  let isPassword = $derived(type === 'password');
  let describedBy = $derived(
    [hint ? `${id}-petunjuk` : '', error ? `${id}-galat` : ''].filter(Boolean).join(' ') ||
      undefined,
  );
</script>

<div class="flex flex-col gap-1.5">
  <label for={id} class="text-kecil font-semibold">{label}</label>
  <div class="relative flex">
    <input
      {id}
      {name}
      type={isPassword && isRevealed ? 'text' : type}
      bind:value
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={describedBy}
      class="min-h-11 w-full rounded-kontrol border-[1.5px] bg-lembar px-3.5 py-2.5 text-isi text-tinta disabled:border-garis-tipis disabled:bg-kanvas disabled:opacity-100 {error
        ? 'border-cap-merah'
        : 'border-garis-isian'} {isPassword ? 'pr-12' : ''}"
      {...rest}
    />
    {#if isPassword}
      <button
        type="button"
        class="absolute inset-y-0 right-0 inline-flex min-w-11 items-center justify-center rounded-kontrol text-tinta-redup"
        aria-label={isRevealed ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
        aria-pressed={isRevealed}
        aria-controls={id}
        onclick={() => (isRevealed = !isRevealed)}
      >
        <Ikon name={isRevealed ? 'mata-tutup' : 'mata'} size={REVEAL_ICON_SIZE} />
      </button>
    {/if}
  </div>
  {#if hint}
    <p id="{id}-petunjuk" class="text-[13px] leading-[18px] text-tinta-redup">{hint}</p>
  {/if}
  {#if error}
    <p id="{id}-galat" class="text-[13px] leading-[18px] font-semibold text-cap-merah">{error}</p>
  {/if}
</div>
