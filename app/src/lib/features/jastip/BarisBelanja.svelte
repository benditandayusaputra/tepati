<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import CatatBelanja from './CatatBelanja.svelte';
  import { LINE_STATUS } from './labels';
  import type { ShoppingLine } from './types';

  interface Props {
    line: ShoppingLine;
    canRecord: boolean;
    sharedReceipt: string | null;
    timezone: string;
  }

  let { line, canRecord, sharedReceipt, timezone }: Props = $props();
  let subject = $derived(`${line.name} ${line.order_number}`);
  let isOpen = $derived(canRecord && line.status === 'PENDING' && line.order_status === 'ACTIVE');
</script>

<li class="flex flex-col gap-2 rounded-kontrol border border-garis-tipis p-3.5">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <a
      href="/app/jastip/pesanan/{line.order_id}"
      class="inline-flex min-h-11 items-center font-bold angka">{line.order_number}</a
    >
    <Chip
      label={LINE_STATUS[line.status] ?? line.status}
      tone={line.status === 'AWAITING_APPROVAL' ? 'peringatan' : 'umum'}
    />
  </div>
  <p class="text-kecil">{line.buyer_name}</p>
  <p class="text-kecil text-tinta-redup angka">
    {line.qty} unit, batas {formatRupiah(line.cap)} per unit{line.status === 'BOUGHT'
      ? `. Struk ${formatRupiah(line.line_total)}`
      : ''}
  </p>
  {#if line.status === 'AWAITING_APPROVAL' && line.approval_due_at}
    <p class="text-kecil font-semibold text-cap-kuning">
      Menunggu persetujuan {line.buyer_name} sampai
      {formatDateTimeInZone(line.approval_due_at, timezone)}.
    </p>
  {/if}
  {#if line.status === 'UNAVAILABLE' && line.note}
    <p class="text-kecil text-tinta-redup">Alasan: {line.note}.</p>
  {/if}
  {#if isOpen}
    <CatatBelanja
      lineID={line.id}
      lineQty={line.qty}
      {subject}
      orderNumber={line.order_number}
      {timezone}
      {sharedReceipt}
    />
  {/if}
</li>
