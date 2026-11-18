<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    lineID: string;
    lineQty: number;
    subject: string;
    orderNumber: string;
    timezone: string;
    sharedReceipt?: string | null;
  }

  let { lineID, lineQty, subject, orderNumber, timezone, sharedReceipt = null }: Props = $props();

  const UNAVAILABLE_NOTE = 'Tidak tersedia di tempat belanja';
  const SHARED_NOTE = 'Memakai foto struk di tempat ini.';

  const action = new ActionState();
  let qty = $state<number | null>(null);
  let total = $state<number | null>(null);
  let photos = $state<string[]>([]);

  function stamp(): string {
    return photoStampText({
      documentNumber: orderNumber,
      stage: 'KIRIM',
      takenAt: new Date(),
      timezone,
    });
  }

  function record(isBought: boolean) {
    void action.run({
      method: 'POST',
      path: `/jastip/lines/${lineID}/shopping`,
      body: {
        is_bought: isBought,
        qty: qty ?? lineQty,
        total: total ?? 0,
        receipt_file_id: photos[0] ?? sharedReceipt,
        note: isBought ? '' : UNAVAILABLE_NOTE,
      },
      success: isBought ? 'Belanja tercatat.' : 'Barang dicatat tidak tersedia.',
    });
  }
</script>

<div class="flex flex-col gap-2 border-t border-garis-tipis pt-2">
  {#if action.error}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{action.error}</p>
  {/if}
  <div class="grid grid-cols-[minmax(0,1fr)] gap-2 tablet:grid-cols-2">
    <Isian
      label="Jumlah terbeli {subject}"
      name="qty"
      type="number"
      min="1"
      max={lineQty}
      bind:value={qty}
    />
    <IsianRupiah label="Total struk {subject}" name="total" bind:amount={total} />
  </div>
  {#if sharedReceipt}
    <p class="text-kecil text-tinta-redup">{SHARED_NOTE}</p>
  {:else}
    <FotoBukti label="Foto struk {subject}" bind:photos {stamp} max={1} />
  {/if}
  <div class="flex flex-wrap gap-2">
    <Tombol onclick={() => record(true)} isBusy={action.isBusy}>Simpan terbeli {subject}</Tombol>
    <Tombol variant="garis" onclick={() => record(false)}>{subject} tidak tersedia</Tombol>
  </div>
</div>
