<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { MATERIAL_KINDS, UNITS } from './labels';

  const action = new ActionState();
  let name = $state('');
  let unit = $state('GRAM');
  let kind = $state('RAW');

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: '/ledger/materials',
      body: { name, unit, kind },
      success: `${name} ditambahkan.`,
      onDone: () => {
        name = '';
      },
    });
  }
</script>

<form
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
  onsubmit={submit}
>
  <h2 class="text-judul-kartu font-bold">Tambah bahan</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Isian
    label="Nama bahan"
    name="name"
    required
    maxlength={80}
    bind:value={name}
    error={action.fields.name}
  />
  <Pilihan label="Satuan dasar" name="unit" options={optionsOf(UNITS)} bind:value={unit} />
  <Pilihan label="Jenis bahan" name="kind" options={optionsOf(MATERIAL_KINDS)} bind:value={kind} />
  <Tombol type="submit" isBusy={action.isBusy}>Tambah bahan</Tombol>
</form>
