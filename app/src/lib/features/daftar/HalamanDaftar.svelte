<script lang="ts">
  import type { PagingHrefs } from '#lib/domain/daftar.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { LIST_LABELS } from './labels';

  interface Props {
    label: string;
    hrefs: PagingHrefs;
  }

  let { label, hrefs }: Props = $props();
</script>

{#if hrefs.first || hrefs.next}
  <nav aria-label="Halaman {label}" class="flex flex-wrap items-center justify-between gap-3">
    {#if hrefs.first}
      <Tombol variant="garis" href={hrefs.first}>{LIST_LABELS.first}</Tombol>
    {/if}
    {#if hrefs.next}
      <Tombol variant="garis" href={hrefs.next} class="ml-auto">{LIST_LABELS.next}</Tombol>
    {/if}
  </nav>
{/if}
