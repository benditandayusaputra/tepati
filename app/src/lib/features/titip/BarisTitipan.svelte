<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Penghitung from '#lib/ui/Penghitung.svelte';
  import type { DropLine } from './drop.svelte';

  interface Props {
    lines: DropLine[];
    errors: Record<string, string>;
  }

  let { lines = $bindable(), errors }: Props = $props();
</script>

<ul class="flex flex-col gap-3">
  {#each lines as line, index (line.productID)}
    <li class="flex flex-col gap-3 rounded-kontrol bg-lembar p-4 shadow-lembar">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span class="font-bold">{line.productName}</span>
        <Penghitung label="Jumlah {line.productName}" bind:value={line.qty} />
      </div>
      {#if line.qty > 0}
        <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
          <Isian
            label="Kedaluwarsa {line.productName}"
            name="expiry"
            type="date"
            bind:value={line.expiry}
            error={errors[`lines.${index}.expiry_date`]}
          />
          <p class="self-end text-kecil text-tinta-redup">
            Nilai bila terjual {formatRupiah(line.qty * line.retailPrice)}
          </p>
        </div>
      {/if}
    </li>
  {/each}
</ul>
