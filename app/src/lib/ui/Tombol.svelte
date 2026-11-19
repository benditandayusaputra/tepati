<script lang="ts">
  import type { ButtonVariant } from './types';
  import type { Snippet } from 'svelte';
  import type { HTMLButtonAttributes } from 'svelte/elements';

  interface Props extends HTMLButtonAttributes {
    variant?: ButtonVariant;
    href?: string;
    download?: string;
    isBusy?: boolean;
    children: Snippet;
  }

  let {
    variant = 'utama',
    href,
    download,
    isBusy = false,
    children,
    class: extra = '',
    ...rest
  }: Props = $props();

  const VARIANTS: Record<ButtonVariant, string> = {
    utama: 'bg-karbon text-putih border-transparent hover:bg-tinta',
    garis: 'bg-lembar text-tinta border-garis-isian hover:border-tinta',
    setuju: 'bg-cap-hijau text-putih border-transparent',
    tolak: 'bg-lembar text-cap-merah border-cap-merah',
  };

  let classes = $derived(
    `inline-flex min-h-11 items-center justify-center gap-2 rounded-kontrol border-[1.5px] px-5 py-3 text-center text-[15px] leading-5 font-bold no-underline transition-[color,background-color,border-color,box-shadow,transform] duration-150 not-disabled:hover:shadow-angkat not-disabled:active:translate-y-0 motion-safe:not-disabled:hover:-translate-y-0.5 disabled:cursor-not-allowed disabled:opacity-60 aria-busy:cursor-wait aria-busy:opacity-90 ${VARIANTS[variant]} ${extra}`,
  );
</script>

{#if href}
  <a {href} {download} class={classes}>{@render children()}</a>
{:else}
  <button
    type="button"
    class={classes}
    aria-busy={isBusy}
    {...rest}
    disabled={isBusy || rest.disabled}
  >
    {#if isBusy}
      <svg
        class="size-[18px] flex-none animate-spin motion-reduce:animate-none"
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
      >
        <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="3" opacity="0.25" />
        <path
          d="M21 12a9 9 0 0 0-9-9"
          stroke="currentColor"
          stroke-width="3"
          stroke-linecap="round"
        />
      </svg>
    {/if}
    {@render children()}
  </button>
{/if}
