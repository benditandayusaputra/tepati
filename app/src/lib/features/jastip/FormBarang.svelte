<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    sessionID: string;
  }

  let { sessionID }: Props = $props();
  const action = new ActionState();
  let name = $state('');
  let place = $state('');
  let estimate = $state<number | null>(null);

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/jastip/sessions/${sessionID}/items`,
      body: { name, place, estimate: estimate ?? 0, per_buyer_limit: 0 },
      success: `${name} masuk katalog.`,
      onDone: () => {
        name = '';
        estimate = null;
      },
    });
  }
</script>

<form class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar" onsubmit={submit}>
  <h2 class="text-judul-kartu font-bold">Tambah barang katalog</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Isian
    label="Nama barang"
    name="name"
    required
    maxlength={80}
    bind:value={name}
    error={action.fields.name}
  />
  <Isian label="Tempat beli" name="place" maxlength={80} bind:value={place} />
  <IsianRupiah label="Perkiraan harga" name="estimate" bind:amount={estimate} />
  <Tombol type="submit" isBusy={action.isBusy}>Tambah barang</Tombol>
</form>
