<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { Material } from './types';

  interface Props {
    materials: Material[];
  }

  let { materials }: Props = $props();
  const action = new ActionState();
  let materialID = $state('');
  let counted = $state<number | null>(null);
  let options = $derived(
    materials.map((material) => ({ value: material.id, label: material.name })),
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/ledger/materials/${materialID}/count`,
      body: { counted: counted ?? 0 },
      success: 'Opname bahan disimpan.',
    });
  }
</script>

<form
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
  onsubmit={submit}
>
  <h2 class="text-judul-kartu font-bold">Opname bahan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Pilihan
    label="Bahan dihitung"
    name="material"
    placeholder="Pilih bahan"
    {options}
    bind:value={materialID}
  />
  <Isian label="Jumlah fisik" name="counted" type="number" min="0" required bind:value={counted} />
  <Tombol type="submit" variant="garis" isBusy={action.isBusy}>Simpan opname</Tombol>
</form>
