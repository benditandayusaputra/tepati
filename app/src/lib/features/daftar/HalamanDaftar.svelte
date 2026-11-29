<script lang="ts">
  import { afterNavigate, goto } from '$app/navigation';
  import type { PagingHrefs } from '#lib/domain/daftar.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { LIST_LABELS } from './labels';

  interface Props {
    label: string;
    hrefs: PagingHrefs;
  }

  let { label, hrefs }: Props = $props();
  let isPreviousPageInHistory = false;

  afterNavigate(({ from, to }) => {
    isPreviousPageInHistory = from?.url.pathname === to?.url.pathname;
  });

  function openPreviousPage(firstHref: string) {
    if (isPreviousPageInHistory) history.back();
    else void goto(firstHref);
  }
</script>

{#if hrefs.first || hrefs.next}
  <nav aria-label="Halaman {label}" class="flex flex-wrap items-center justify-between gap-3">
    {#if hrefs.first}
      {@const firstHref = hrefs.first}
      <Tombol variant="garis" onclick={() => openPreviousPage(firstHref)}>
        {LIST_LABELS.previous}
      </Tombol>
    {/if}
    {#if hrefs.next}
      <Tombol variant="garis" href={hrefs.next} class="ml-auto">{LIST_LABELS.next}</Tombol>
    {/if}
  </nav>
{/if}
