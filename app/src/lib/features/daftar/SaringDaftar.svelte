<script lang="ts">
  import { isFiltered, MAX_QUERY_LENGTH, type FilterValues } from '#lib/domain/daftar.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { LIST_LABELS } from './labels';
  import type { FilterField } from './types';

  interface Props {
    label: string;
    fields: FilterField[];
    values: FilterValues;
    clearHref: string;
  }

  let { label, fields, values, clearHref }: Props = $props();

  const SUMMARY_ICON_SIZE = 18;
  const INLINE_ROW = 'grid grid-cols-[minmax(0,1fr)_auto]';
  const GRID = 'grid grid-cols-[repeat(auto-fit,minmax(min(100%,13rem),1fr))] items-start gap-3';

  let search = $derived(fields.find((field) => field.kind === 'cari'));
  let others = $derived(fields.filter((field) => field.kind !== 'cari'));
  let activeOthers = $derived(others.filter((field) => (values[field.name] ?? '') !== '').length);

  function applyOnChange(event: Event & { currentTarget: HTMLFormElement }) {
    const isSearch = event.target instanceof HTMLInputElement && event.target.type === 'search';
    if (!isSearch) event.currentTarget.requestSubmit();
  }
</script>

{#snippet fieldOf(field: FilterField)}
  {#if field.kind === 'pilihan'}
    <Pilihan
      name={field.name}
      label={field.label}
      placeholder={field.placeholder}
      options={field.options}
      value={values[field.name] ?? ''}
    />
  {:else if field.kind === 'tanggal'}
    <Isian
      type="date"
      name={field.name}
      label={field.label}
      hint={field.hint}
      value={values[field.name] ?? ''}
      max={field.name === 'dari' ? values.sampai || undefined : undefined}
      min={field.name === 'sampai' ? values.dari || undefined : undefined}
    />
  {/if}
{/snippet}

<form
  method="GET"
  role="search"
  aria-label="Filter {label}"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-lembar"
  onchange={applyOnChange}
>
  {#if search}
    <div class="{INLINE_ROW} items-end gap-2">
      <Isian
        type="search"
        name="q"
        label={search.label}
        value={values.q ?? ''}
        maxlength={MAX_QUERY_LENGTH}
      />
      <Tombol type="submit">{LIST_LABELS.search}</Tombol>
    </div>
    {#if others.length > 0}
      <details open={activeOthers > 0}>
        <summary class="flex min-h-11 cursor-pointer items-center gap-2 font-semibold">
          <Ikon name="saring" size={SUMMARY_ICON_SIZE} />
          {LIST_LABELS.others}{activeOthers > 0 ? ` (${activeOthers} aktif)` : ''}
        </summary>
        <div class="{GRID} pt-3">
          {#each others as field (field.name)}
            {@render fieldOf(field)}
          {/each}
        </div>
      </details>
    {/if}
  {:else}
    <div class={GRID}>
      {#each others as field (field.name)}
        {@render fieldOf(field)}
      {/each}
    </div>
  {/if}
  {#if isFiltered(values)}
    <a href={clearHref} class="inline-flex min-h-11 items-center self-start font-semibold underline"
      >{LIST_LABELS.clear}</a
    >
  {/if}
</form>
