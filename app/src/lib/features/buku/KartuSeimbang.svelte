<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import { permilLabel } from './period';

  interface Props {
    ratioPermil: number;
    totalDebit: number;
    totalCredit: number;
    caption: string;
  }

  let { ratioPermil, totalDebit, totalCredit, caption }: Props = $props();
  const id = $props.id();
  let isBalanced = $derived(totalDebit === totalCredit);
</script>

<section aria-labelledby="{id}-judul" class="rounded-kartu bg-lembar p-[18px]">
  <div class="flex flex-wrap items-start justify-between gap-2">
    <h3 id="{id}-judul" class="text-judul-kartu font-bold">Rasio terkonfirmasi</h3>
    {#if isBalanced}
      <Cap text="SEIMBANG" label="Neraca saldo seimbang" />
    {/if}
  </div>
  <p class="mt-2 text-angka-kunci font-extrabold angka">{permilLabel(ratioPermil)}</p>
  <p class="text-kecil text-tinta-redup">{caption}</p>
  {#if isBalanced}
    <p class="mt-3 text-kecil">Debit dan kredit neraca saldo sama, {formatRupiah(totalDebit)}.</p>
  {:else}
    <p class="mt-3 text-kecil font-semibold text-cap-merah">
      Debit dan kredit neraca saldo belum sama. Periksa Neraca saldo.
    </p>
  {/if}
</section>
