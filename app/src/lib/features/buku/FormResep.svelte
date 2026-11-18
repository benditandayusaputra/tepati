<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { UNITS } from './labels';
  import { RecipeDraft } from './recipe.svelte';
  import type { CostView, Material } from './types';

  interface Props {
    productID: string;
    cost: CostView;
    materials: Material[];
  }

  let { productID, cost, materials }: Props = $props();
  const action = new ActionState();
  const draft = new RecipeDraft(() => cost);
  let options = $derived(
    materials.map((material) => ({
      value: material.id,
      label: `${material.name} (${UNITS[material.unit] ?? material.unit})`,
    })),
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'PUT',
      path: `/ledger/products/${productID}/recipe`,
      body: draft.body(),
      success: 'Resep disimpan.',
    });
  }
</script>

<form
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
  onsubmit={submit}
>
  <h2 class="text-judul-kartu font-bold">Resep per adonan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Isian
    label="Hasil per adonan"
    name="yield"
    type="number"
    min="1"
    required
    bind:value={draft.yieldQty}
  />
  <IsianRupiah
    label="Biaya konversi standar per adonan"
    name="conversion"
    bind:amount={draft.conversion}
  />
  {#each draft.rows as row, index (index)}
    <div
      class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]"
    >
      <Pilihan
        label="Bahan {index + 1}"
        name="material"
        placeholder="Pilih bahan"
        {options}
        bind:value={row.materialID}
      />
      <Isian
        label="Jumlah bahan {index + 1}"
        name="qty"
        type="number"
        min="1"
        bind:value={row.qty}
      />
    </div>
    <label class="flex min-h-11 items-center gap-3 text-kecil">
      <input type="checkbox" class="size-5 accent-karbon" bind:checked={row.isPerUnit} />
      Bahan {index + 1} dipakai per unit hasil, misalnya kemasan
    </label>
  {/each}
  <Tombol type="submit" isBusy={action.isBusy}>Simpan resep</Tombol>
</form>
