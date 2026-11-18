<script lang="ts">
  import { page } from '$app/state';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { LABELS } from './labels';
  import {
    CUSTOM_RANGE,
    keptParams,
    RANGE_LABELS,
    RANGE_ORDER,
    rangeChoiceOf,
    rangeHref,
  } from './range';
  import type { RangeState, TabKey } from './types';

  interface Props {
    tab: TabKey;
    state: RangeState;
  }

  let { tab, state }: Props = $props();

  let choice = $derived(rangeChoiceOf(page.url));
</script>

<div class="flex flex-col gap-3 print:hidden" data-sveltekit-noscroll data-sveltekit-keepfocus>
  <nav aria-label={LABELS.rangeNav}>
    <ul class="flex flex-wrap gap-1 rounded-ikon border-[1.5px] border-garis-tipis bg-lembar p-1">
      {#each RANGE_ORDER as key (key)}
        {@const isCurrent = choice.key === key}
        <li>
          <a
            href={rangeHref(page.url, key, tab)}
            aria-current={isCurrent ? 'true' : undefined}
            class="inline-flex min-h-11 items-center rounded-[9px] px-4 text-[15px] font-bold no-underline {isCurrent
              ? 'bg-karbon text-putih'
              : 'text-tinta-redup'}">{RANGE_LABELS[key]}</a
          >
        </li>
      {/each}
    </ul>
  </nav>
  {#if choice.key === CUSTOM_RANGE}
    <form method="GET" class="flex flex-wrap items-start gap-3">
      <input type="hidden" name="rentang" value={CUSTOM_RANGE} />
      <input type="hidden" name="tab" value={tab} />
      {#each keptParams(page.url, ['tanggal']) as [name, value] (name)}
        <input type="hidden" {name} {value} />
      {/each}
      <Isian
        type="date"
        name="dari"
        label={LABELS.from}
        required
        value={choice.from || state.period?.from || ''}
        error={state.errors.from}
      />
      <Isian
        type="date"
        name="sampai"
        label={LABELS.to}
        required
        value={choice.to || state.period?.to || ''}
        error={state.errors.to}
      />
      <Tombol type="submit" variant="garis" class="mt-6.5">{LABELS.show}</Tombol>
    </form>
  {/if}
</div>
