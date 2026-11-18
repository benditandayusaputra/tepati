<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { orderSteps, type StepState } from './linimasa';
  import type { JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();
  let steps = $derived(orderSteps(order));

  const BAR: Record<StepState, string> = {
    selesai: 'bg-karbon',
    sekarang: 'bg-cap-kuning',
    nanti: 'bg-garis-tipis',
  };
  const STATE_WORD: Record<StepState, string> = {
    selesai: 'sudah',
    sekarang: 'sekarang',
    nanti: 'belum',
  };
</script>

<ol
  aria-label="Linimasa pesanan"
  class="flex flex-col gap-2 rounded-kartu bg-lembar p-4 tablet:flex-row laptop:p-5"
>
  {#each steps as step (step.key)}
    <li class="flex flex-col gap-1 tablet:flex-1">
      <div class="h-1.5 rounded-cap {BAR[step.state]}" aria-hidden="true"></div>
      <span class={step.state === 'nanti' ? 'text-tinta-redup' : 'font-semibold'}>{step.label}</span
      >
      <span class="sr-only">{STATE_WORD[step.state]}</span>
      {#if step.at}
        <span class="text-[13px] leading-[18px] text-tinta-redup angka">
          {formatDateTimeInZone(step.at, order.session.timezone)}
        </span>
      {/if}
    </li>
  {/each}
</ol>
