<script lang="ts">
  import Chip from '#lib/ui/Chip.svelte';
  import type { OrderRow } from './pesanan';

  interface Props {
    row: OrderRow;
  }

  let { row }: Props = $props();
</script>

<li>
  <article
    aria-label={row.number}
    class="flex h-full flex-col gap-2 rounded-kontrol border border-garis-tipis bg-lembar p-3.5"
  >
    <div class="flex flex-wrap items-center justify-between gap-2">
      <a
        href="/app/jastip/pesanan/{row.id}"
        class="inline-flex min-h-11 items-center font-bold angka">{row.number}</a
      >
      <span class="font-semibold angka">{row.amount}</span>
    </div>
    <p class="font-semibold">{row.title}</p>
    {#if row.detail || row.date}
      <p class="text-kecil text-tinta-redup">
        {[row.detail, row.date].filter(Boolean).join(', ')}
      </p>
    {/if}
    <div class="flex flex-wrap gap-2">
      {#each row.chips as chip (chip.label)}<Chip label={chip.label} tone={chip.tone} />{/each}
    </div>
  </article>
</li>
