<script lang="ts" generics="T extends { period: Period }">
  import { invalidateAll } from '$app/navigation';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Kerangka from '#lib/ui/Kerangka.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Snippet } from 'svelte';
  import { LABELS } from './labels';
  import type { Loading, Period, RangeState } from './types';

  interface Props {
    report: Loading<T> | undefined;
    controls?: Snippet<[RangeState]>;
    children: Snippet<[T]>;
  }

  let { report, controls, children }: Props = $props();

  const NO_RANGE_STATE: RangeState = { errors: {}, period: null };
  const SKELETON_LINES = 3;

  function failedState(field: string | null, message: string): RangeState {
    return { errors: field ? { [field]: message } : {}, period: null };
  }
</script>

{#snippet retry()}
  <Tombol variant="garis" onclick={() => invalidateAll()}>{LABELS.retry}</Tombol>
{/snippet}

{#if report}
  {#await report}
    {@render controls?.(NO_RANGE_STATE)}
    <div class="flex flex-col gap-4">
      <Kerangka shape="kpi" label={LABELS.loading} />
      <Kerangka shape="baris" lines={SKELETON_LINES} label={LABELS.loading} />
    </div>
  {:then loaded}
    {#if loaded.ok}
      {@render controls?.({ errors: {}, period: loaded.data.period })}
      {@render children(loaded.data)}
    {:else}
      {@render controls?.(failedState(loaded.field, loaded.message))}
      <KeadaanKosong icon="laporan" message={loaded.message}>
        {#if !loaded.field}{@render retry()}{/if}
      </KeadaanKosong>
    {/if}
  {:catch}
    {@render controls?.(NO_RANGE_STATE)}
    <KeadaanKosong icon="laporan" message={LABELS.unavailable}>{@render retry()}</KeadaanKosong>
  {/await}
{/if}
