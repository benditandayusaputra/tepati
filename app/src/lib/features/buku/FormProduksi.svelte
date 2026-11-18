<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { PAID_FROM } from './labels';

  interface Props {
    productID: string;
    today: string;
  }

  let { productID, today }: Props = $props();
  const action = new ActionState();
  let batches = $state(1);
  let actualYield = $state<number | null>(null);
  let conversion = $state<number | null>(null);
  let paidFrom = $state('CASH');

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: '/ledger/productions',
      body: {
        product_id: productID,
        batches,
        actual_yield: actualYield ?? 0,
        conversion_cost: conversion ?? 0,
        paid_from: paidFrom,
        date: today,
      },
      success: 'Produksi dicatat.',
    });
  }
</script>

<form
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
  onsubmit={submit}
>
  <h2 class="text-judul-kartu font-bold">Catat produksi</h2>
  {#if action.error}
    <p role="alert" class="font-semibold text-cap-merah">
      {action.error}
      {#if action.code === 'MATERIAL_INSUFFICIENT'}
        <a href="/app/buku/bahan" class="underline"
          >Catat pembelian yang terlewat atau opname bahan</a
        >
      {/if}
    </p>
  {/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Isian label="Jumlah adonan" name="batches" type="number" min="1" required bind:value={batches} />
  <Isian
    label="Hasil nyata"
    name="actual_yield"
    type="number"
    min="0"
    required
    bind:value={actualYield}
  />
  <IsianRupiah label="Biaya konversi nyata" name="conversion" bind:amount={conversion} />
  <Pilihan
    label="Biaya dibayar dari"
    name="paid_from"
    options={optionsOf(PAID_FROM)}
    bind:value={paidFrom}
  />
  <Tombol type="submit" isBusy={action.isBusy}>Simpan produksi</Tombol>
</form>
