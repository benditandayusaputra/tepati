<script lang="ts">
  import { formatLocalDate, formatLocalMonth } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import DialogSetorPajak from './DialogSetorPajak.svelte';
  import type { AccountOption } from './akun';
  import { isOverdue } from './pajak';
  import type { TaxMonth } from './types-laporan';

  interface Props {
    months: TaxMonth[];
    cashOptions: AccountOption[];
    today: string;
    onDone: (message: string) => void;
  }

  let { months, cashOptions, today, onDone }: Props = $props();
  let selected = $state<TaxMonth | null>(null);
  let isOpen = $state(false);

  function open(month: TaxMonth) {
    selected = month;
    isOpen = true;
  }
</script>

<section aria-labelledby="perlu-setor" class="flex flex-col gap-3">
  <h2 id="perlu-setor" class="text-judul-kartu font-bold">Perlu disetor</h2>
  {#each months as month (month.month)}
    {@const label = formatLocalMonth(month.month)}
    {@const isLate = isOverdue(month, today)}
    <article
      class="flex flex-wrap items-center justify-between gap-3 rounded-kontrol bg-lembar p-4"
    >
      <div class="flex flex-col">
        <h3 class="font-bold">Masa {label}</h3>
        <p class="text-kecil {isLate ? 'font-semibold text-cap-merah' : 'text-tinta-redup'}">
          {formatRupiah(month.tax)}, jatuh tempo {formatLocalDate(month.due_on)}
        </p>
      </div>
      <Tombol variant="garis" onclick={() => open(month)}>
        Catat setor<span class="sr-only"> {label}</span>
      </Tombol>
    </article>
  {:else}
    <KeadaanKosong message="Tidak ada PPh final yang perlu disetor." />
  {/each}
</section>

{#if selected}
  <DialogSetorPajak month={selected} {cashOptions} {today} bind:isOpen {onDone} />
{/if}
