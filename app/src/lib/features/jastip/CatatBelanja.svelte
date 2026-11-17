<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { JastipOrder, OrderLine } from './types';

  interface Props {
    order: JastipOrder;
    line: OrderLine;
  }

  let { order, line }: Props = $props();
  const action = new ActionState();
  let qty = $state<number | null>(null);
  let total = $state<number | null>(null);
  let photos = $state<string[]>([]);

  function stamp(): string {
    return photoStampText({
      documentNumber: order.number,
      stage: 'KIRIM',
      takenAt: new Date(),
      timezone: order.session.timezone,
    });
  }

  function record(isBought: boolean) {
    void action.run({
      method: 'POST',
      path: `/jastip/lines/${line.id}/shopping`,
      body: {
        is_bought: isBought,
        qty: qty ?? line.qty,
        total: total ?? 0,
        receipt_file_id: photos[0] ?? null,
        note: isBought ? '' : 'Tidak tersedia di tempat belanja',
      },
    });
  }
</script>

<div class="flex flex-col gap-2 border-t border-garis-tipis pt-2">
  {#if action.error}<p role="alert" class="text-kecil font-semibold text-cap-merah">
      {action.error}
    </p>{/if}
  <div class="grid grid-cols-[minmax(0,1fr)] gap-2 tablet:grid-cols-2">
    <Isian
      label="Jumlah terbeli {line.name}"
      name="qty"
      type="number"
      min="1"
      max={line.qty}
      bind:value={qty}
    />
    <IsianRupiah label="Total struk {line.name}" name="total" bind:amount={total} />
  </div>
  <FotoBukti label="Foto struk {line.name}" bind:photos {stamp} max={1} />
  <div class="flex flex-wrap gap-2">
    <Tombol onclick={() => record(true)} isBusy={action.isBusy}>Simpan terbeli {line.name}</Tombol>
    <Tombol variant="garis" onclick={() => record(false)}>{line.name} tidak tersedia</Tombol>
  </div>
</div>
