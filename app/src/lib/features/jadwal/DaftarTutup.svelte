<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { CLOSURE_KIND_LABELS, TIMELINESS_LABELS, type Closure } from './types';

  interface Props {
    closures: Closure[];
    timezone: string;
    canCancel?: boolean;
  }

  let { closures, timezone, canCancel = true }: Props = $props();
</script>

{#if closures.length === 0}
  <p class="rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada pengumuman tutup.</p>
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
          <form method="POST" action="?/cancel" class="mt-3">
            <input type="hidden" name="id" value={closure.id} />
            <Tombol type="submit" variant="tolak">Batalkan {closure.number}</Tombol>
          </form>
        {/if}
      </li>
    {/each}
  </ul>
{/if}
