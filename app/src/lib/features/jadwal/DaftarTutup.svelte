<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import type { LinkAction } from '#lib/features/daftar/types.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { CLOSURE_KIND_LABELS, TIMELINESS_LABELS, type Closure } from './types';

  interface Props {
    closures: Closure[];
    timezone: string;
    canCancel?: boolean;
    emptyAction?: LinkAction;
  }

  let { closures, timezone, canCancel = true, emptyAction }: Props = $props();
  const confirmation = useConfirmation();
</script>

{#if closures.length === 0}
  <KeadaanKosong icon="toko-tutup" message="Belum ada pengumuman tutup.">
    {#if emptyAction}
      <Tombol variant="garis" href={emptyAction.href}>{emptyAction.label}</Tombol>
    {/if}
  </KeadaanKosong>
{:else}
  <ul class="flex flex-col gap-3">
    {#each closures as closure (closure.id)}
      <li class="rounded-kartu bg-lembar p-4 shadow-lembar">
        <p class="font-mono text-kecil font-semibold">{closure.number}</p>
        <p class="font-bold">{CLOSURE_KIND_LABELS[closure.kind]}</p>
        <p class="text-kecil">
          {formatDateTimeInZone(closure.starts_at, timezone)} sampai
          {formatDateTimeInZone(closure.ends_at, timezone)}
        </p>
        {#if closure.reason}
          <p class="mt-1 text-kecil text-tinta-redup">{closure.reason}</p>
        {/if}
        {#if closure.statuses.length > 0}
          <ul class="mt-2 text-kecil">
            {#each closure.statuses as status (status.partnership_id)}
              <li>{status.consignor_name}: {TIMELINESS_LABELS[status.timeliness]}</li>
            {/each}
          </ul>
        {/if}
        {#if canCancel}
          <form
            method="POST"
            action="?/cancel"
            class="mt-3"
            onsubmit={confirmation.submitAfterConfirm({
              title: `Batalkan ${closure.number}?`,
              message: 'Pengumuman tutup ini dibatalkan dan mitra diberi tahu.',
              confirmLabel: `Batalkan ${closure.number}`,
              cancelLabel: 'Kembali',
            })}
          >
            <input type="hidden" name="id" value={closure.id} />
            <Tombol type="submit" variant="tolak">Batalkan {closure.number}</Tombol>
          </form>
        {/if}
      </li>
    {/each}
  </ul>
{/if}
