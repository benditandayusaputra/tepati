<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import type { Receipt } from './types';

  interface Props {
    receipts: Receipt[];
    timezone: string;
  }

  let { receipts, timezone }: Props = $props();

  function progress(verb: string, at: string | null): string {
    return at ? `${verb} ${formatDateTimeInZone(at, timezone)}` : `belum ${verb}`;
  }
</script>

{#if receipts.length > 0}
  <div class="mt-4">
    <h3 class="text-kecil font-semibold">Tanda terima kabar tutup</h3>
    <ul class="mt-2 flex flex-col gap-1 text-kecil">
      {#each receipts as receipt, index (receipt.recipient_name + receipt.sent_at + index)}
        <li>
          {receipt.recipient_name}: {progress('terkirim', receipt.delivered_at)}, {progress(
            'dibaca',
            receipt.read_at,
          )}
        </li>
      {/each}
    </ul>
  </div>
{/if}
