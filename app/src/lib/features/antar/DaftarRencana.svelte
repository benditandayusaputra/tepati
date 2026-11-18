<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { PLAN_STATUS } from './labels';
  import type { DeliveryPlan } from './types';

  interface Props {
    plans: DeliveryPlan[];
  }

  let { plans }: Props = $props();
</script>

<section aria-labelledby="antar-hari-ini" class="flex flex-col gap-3">
  <h2 id="antar-hari-ini" class="text-judul-kartu font-bold">Antar hari ini dan besok</h2>
  {#if plans.length === 0}
    <KeadaanKosong message="Belum ada rencana antar untuk hari ini dan besok." illustration="IL-03">
      <Tombol variant="garis" href="/app/antar#mitra-antar">Lihat toko mitra</Tombol>
    </KeadaanKosong>
  {:else}
    <ul class="flex flex-col gap-2">
      {#each plans as plan (plan.id)}
        <li class="flex flex-col gap-1 rounded-kartu bg-lembar p-4 shadow-lembar">
          <a href="/app/antar/{plan.id}" class="font-semibold underline"
            >{plan.my_side === 'CONSIGNOR' ? plan.store_name : plan.consignor_name}, {plan.number}</a
          >
          <span class="text-kecil">
            {formatDateTimeInZone(plan.window_start, plan.store_timezone)} sampai {formatDateTimeInZone(
              plan.window_end,
              plan.store_timezone,
            )}
          </span>
          <span class="text-kecil font-semibold">{PLAN_STATUS[plan.status] ?? plan.status}</span>
        </li>
      {/each}
    </ul>
  {/if}
</section>
