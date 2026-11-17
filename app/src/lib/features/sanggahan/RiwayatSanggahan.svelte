<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { ROUND_ACTIONS, sideName } from './labels';
  import { proposalRows } from './proposal';
  import type { DisputeDetail } from './types';

  interface Props {
    dispute: DisputeDetail;
  }

  let { dispute }: Props = $props();
</script>

<section aria-labelledby="riwayat-sanggahan" class="rounded-kartu bg-lembar p-5 shadow-lembar">
  <h2 id="riwayat-sanggahan" class="text-judul-kartu font-bold">Riwayat sanggahan</h2>
  <ol class="mt-3 flex flex-col gap-4">
    {#each dispute.rounds as round (round.seq)}
      <li class="border-l-[3px] border-garis-tipis pl-3">
        <p class="font-semibold">
          {sideName(round.side, dispute.store_name, dispute.consignor_name)}: {ROUND_ACTIONS[
            round.action
          ] ?? round.action}
        </p>
        <p class="text-[13px] text-tinta-redup">{formatDate(round.at)}</p>
        {#if round.action === 'PROPOSE'}
          <ul class="mt-1 text-kecil">
            {#each proposalRows(dispute.subject.lines, round.proposal) as row (row.label)}
              <li>{row.label}: tercatat {row.recorded}, diusulkan {row.proposed}</li>
            {/each}
          </ul>
        {/if}
        {#if round.note}<p class="mt-1 text-kecil">{round.note}</p>{/if}
        {#if round.evidence_file_ids.length > 0}
          <ul class="mt-2 flex flex-wrap gap-2">
            {#each round.evidence_file_ids as file, index (file)}
              <li>
                <img
                  src="/api/files/{file}"
                  alt="Bukti putaran {round.seq} nomor {index + 1}"
                  class="size-24 rounded-kontrol object-cover"
                />
              </li>
            {/each}
          </ul>
        {/if}
      </li>
    {/each}
  </ol>
</section>
