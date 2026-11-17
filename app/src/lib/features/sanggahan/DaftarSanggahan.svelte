<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import { DISPUTE_STATUS, SUBJECT_LABELS } from './labels';
  import type { DisputeSummary } from './types';

  interface Props {
    disputes: DisputeSummary[];
  }

  let { disputes }: Props = $props();
</script>

{#if disputes.length === 0}
  <p class="text-kecil text-tinta-redup">Belum ada sanggahan.</p>
{:else}
  <ul class="flex flex-col gap-3">
    {#each disputes as dispute (dispute.id)}
      <li class="rounded-kartu bg-lembar p-4 shadow-lembar">
        <a class="font-semibold underline" href="/app/sanggahan/{dispute.id}"
          >Sanggahan {dispute.number}</a
        >
        <p class="text-kecil">
          {SUBJECT_LABELS[dispute.subject_type]}
          {dispute.subject_number} dengan {dispute.partner_name}
        </p>
        <p class="text-[13px] text-tinta-redup">
          {DISPUTE_STATUS[dispute.status] ?? dispute.status}, dibuka {formatDate(
            dispute.created_at,
          )}
          {#if dispute.turn_side === dispute.my_side}, giliran Anda{/if}
        </p>
      </li>
    {/each}
  </ul>
{/if}
