<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ORDER_STATUS } from '#lib/features/jastip/labels.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { LABELS, timelineLabel } from './labels';
  import { timelineOf } from './linimasa';
  import type { RunningOrder } from './types';

  interface Props {
    orders: RunningOrder[];
  }

  let { orders }: Props = $props();

  const id = $props.id();
</script>

<section
  aria-labelledby="{id}-judul"
  class="flex h-full flex-col gap-3 rounded-kartu bg-lembar p-4 laptop:p-5"
>
  <h2 id="{id}-judul" class="text-judul-kartu font-bold">{LABELS.runningOrders}</h2>
  {#if orders.length === 0}
    <KeadaanKosong illustration="IL-10" message={LABELS.emptyOrders}>
      <Tombol href="/cari/jastip">{LABELS.findSession}</Tombol>
    </KeadaanKosong>
  {:else}
    <ul class="flex flex-col divide-y divide-garis-tipis">
      {#each orders as order (order.id)}
        <li class="flex flex-col gap-1 py-3">
          <a
            href="/app/jastip/pesanan/{order.id}"
            class="inline-flex min-h-11 items-center font-bold">{order.number}</a
          >
          <p class="text-kecil text-tinta-redup">{order.session_title}, {order.jastiper_name}</p>
          <p class="flex flex-wrap justify-between gap-2 text-kecil font-semibold">
            <span>{ORDER_STATUS[order.status] ?? order.status}</span>
            <span class="angka">{formatRupiah(order.bill_total ?? order.estimate_total)}</span>
          </p>
          <ol aria-label={timelineLabel(order.number)} class="mt-2 grid grid-cols-4 gap-1">
            {#each timelineOf(order) as step (step.label)}
              <li class="flex flex-col gap-1 text-[13px] leading-[18px]">
                <span
                  aria-hidden="true"
                  class="h-1.5 rounded-cap {step.isDone ? 'bg-karbon' : 'bg-garis-tipis'}"
                ></span>
                <span class={step.isDone ? 'font-semibold' : 'text-tinta-redup'}>{step.label}</span>
                <span class="sr-only">{step.isDone ? LABELS.done : LABELS.notDone}</span>
              </li>
            {/each}
          </ol>
        </li>
      {/each}
    </ul>
  {/if}
</section>
