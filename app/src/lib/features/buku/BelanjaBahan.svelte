<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { PAID_FROM } from './labels';
  import type { Material } from './types';

  interface Props {
    materials: Material[];
    today: string;
  }

  let { materials, today }: Props = $props();
  const action = new ActionState();
  let materialID = $state('');
  let packages = $state(1);
  let content = $state<number | null>(null);
  let price = $state<number | null>(null);
  let paidFrom = $state('CASH');
  let options = $derived(
    materials.map((material) => ({ value: material.id, label: material.name })),
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/ledger/materials/${materialID}/purchases`,
      body: {
        packages,
        content: content ?? 0,
        price: price ?? 0,
        paid_from: paidFrom,
        date: today,
      },
      success: 'Pembelian bahan dicatat.',
    });
  }
</script>

<form
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
  onsubmit={submit}
>
  <h2 class="text-judul-kartu font-bold">Catat pembelian bahan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Pilihan
    label="Bahan dibeli"
    name="material"
    placeholder="Pilih bahan"
    {options}
    bind:value={materialID}
  />
  <Isian label="Jumlah kemasan" name="packages" type="number" min="1" bind:value={packages} />
  <Isian
    label="Isi per kemasan"
    name="content"
    type="number"
    min="1"
    hint="Dalam satuan dasar, misalnya 25000 gram untuk satu sak 25 kg."
    bind:value={content}
  />
  <IsianRupiah label="Harga total" name="price" bind:amount={price} />
  <Pilihan
    label="Dibayar dari"
    name="paid_from"
    options={optionsOf(PAID_FROM)}
    bind:value={paidFrom}
  />
  <Tombol type="submit" isBusy={action.isBusy}>Simpan pembelian</Tombol>
</form>
