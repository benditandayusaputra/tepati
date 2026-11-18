<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import { untrack } from 'svelte';
  import type { CatalogItem } from './types';

  interface Props {
    sessionID: string;
    item?: CatalogItem;
    onDone?: () => void;
  }

  let { sessionID, item, onDone }: Props = $props();

  const MAX_PER_BUYER = 100;
  const MAX_NAME = 80;
  const LABELS = {
    add: 'Tambah barang katalog',
    addButton: 'Tambah barang',
    perBuyer: 'Batas per pemesan',
    perBuyerHint: 'Kosongkan untuk 100.',
  };

  const action = new ActionState();
  const toasts = useToasts();
  const initial = untrack(() => item);
  let name = $state(initial?.name ?? '');
  let place = $state(initial?.place ?? '');
  let estimate = $state<number | null>(initial?.estimate ?? null);
  let perBuyer = $state<number | null>(initial?.per_buyer_limit ?? null);

  function body() {
    return { name, place, estimate: estimate ?? 0, per_buyer_limit: perBuyer ?? 0 };
  }

  function add() {
    void action.run({
      method: 'POST',
      path: `/jastip/sessions/${sessionID}/items`,
      body: body(),
      success: `${name} masuk katalog.`,
      onDone: () => {
        name = '';
        estimate = null;
        perBuyer = null;
      },
    });
  }

  function save(id: string) {
    const saved = name;
    void action.run({
      method: 'PUT',
      path: `/jastip/items/${id}`,
      body: body(),
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: `${saved} diperbarui.` });
        onDone?.();
      },
    });
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (item) save(item.id);
    else add();
  }
</script>

<form
  class="flex flex-col gap-3 rounded-kartu bg-lembar {item
    ? 'border border-garis-tipis p-3.5'
    : 'p-4 laptop:p-5'}"
  onsubmit={submit}
>
  {#if !item}<h2 class="text-judul-kartu font-bold">{LABELS.add}</h2>{/if}
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Isian
    label="Nama barang"
    name="name"
    required
    maxlength={MAX_NAME}
    bind:value={name}
    error={action.fields.name}
  />
  <Isian label="Tempat beli" name="place" maxlength={MAX_NAME} bind:value={place} />
  <IsianRupiah label="Perkiraan harga" name="estimate" bind:amount={estimate} />
  <Isian
    label={LABELS.perBuyer}
    name="per_buyer_limit"
    type="number"
    min="1"
    max={MAX_PER_BUYER}
    hint={LABELS.perBuyerHint}
    bind:value={perBuyer}
    error={action.fields.per_buyer_limit}
  />
  <Tombol type="submit" isBusy={action.isBusy}>
    {item ? `Simpan ${item.name}` : LABELS.addButton}
  </Tombol>
</form>
