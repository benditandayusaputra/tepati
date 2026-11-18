<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { useToasts } from '#lib/ui/toast.svelte.ts';
  import FormBarang from './FormBarang.svelte';
  import type { CatalogItem } from './types';

  interface Props {
    sessionID: string;
    items: CatalogItem[];
    isDraft: boolean;
  }

  let { sessionID, items, isDraft }: Props = $props();

  const LABELS = {
    heading: 'Katalog',
    empty: 'Katalog masih kosong.',
    deleteBody: 'Barang ini hilang dari draf sesi.',
    back: 'Kembali',
  };

  const action = new ActionState();
  const toasts = useToasts();
  let editingID = $state('');
  const confirmation = useConfirmation();

  async function askDelete(item: CatalogItem) {
    const isConfirmed = await confirmation.ask({
      title: `Hapus ${item.name} dari katalog?`,
      message: LABELS.deleteBody,
      confirmLabel: `Hapus ${item.name}`,
      cancelLabel: LABELS.back,
    });
    if (isConfirmed) remove(item);
  }

  function remove(item: CatalogItem) {
    void action.run({
      method: 'DELETE',
      path: `/jastip/items/${item.id}`,
      onDone: () => {
        toasts.show({ tone: 'berhasil', message: `${item.name} dihapus dari katalog.` });
      },
    });
  }
</script>

<section
  aria-labelledby="katalog"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
>
  <h2 id="katalog" class="text-judul-kartu font-bold">{LABELS.heading}</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <ul class="flex flex-col divide-y divide-garis-tipis">
    {#each items as item (item.id)}
      <li class="flex flex-col gap-2 py-3">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="flex min-w-0 flex-col">
            <span class="font-semibold">{item.name}{item.place ? `, ${item.place}` : ''}</span>
            <span class="text-kecil text-tinta-redup angka">
              {formatRupiah(item.estimate)}, paling banyak {item.per_buyer_limit} per pemesan
            </span>
          </div>
          {#if isDraft}
            <div class="flex flex-wrap gap-2">
              <Tombol
                variant="garis"
                onclick={() => (editingID = editingID === item.id ? '' : item.id)}
                >Ubah {item.name}</Tombol
              >
              <Tombol variant="tolak" onclick={() => void askDelete(item)}>Hapus {item.name}</Tombol
              >
            </div>
          {/if}
        </div>
        {#if isDraft && editingID === item.id}
          <FormBarang {sessionID} {item} onDone={() => (editingID = '')} />
        {/if}
      </li>
    {:else}
      <li class="py-3 text-kecil text-tinta-redup">{LABELS.empty}</li>
    {/each}
  </ul>
</section>
