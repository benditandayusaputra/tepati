<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { formatDateInZone, formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { HANDOVERS, RATING_SCALE, feeLabel, ratingValue } from '#lib/features/jastip/labels.ts';
  import type { SessionCard } from '#lib/features/jastip/types.ts';

  let { session }: { session: SessionCard } = $props();
</script>

<li class="flex flex-col gap-1 rounded-kartu bg-lembar p-4">
  <a href="/jastip/{session.code}" class="text-besar font-bold">{session.title}</a>
  <span class="text-kecil text-tinta-redup">
    Oleh {session.jastiper_name}, Tingkat {session.tier}. Kode
    <span class="angka">{session.code}</span>
  </span>
  <span class="text-kecil">
    Batas pesan {formatDateTimeInZone(session.order_deadline, session.timezone)}
  </span>
  <span class="text-kecil">Belanja {formatDateInZone(session.shop_start, session.timezone)}</span>
  <span class="text-kecil">
    Tiba {formatDateInZone(session.arrive_from, session.timezone)} sampai
    {formatDateInZone(session.arrive_to, session.timezone)}
  </span>
  <span class="text-kecil">
    Upah {feeLabel(session)}, {HANDOVERS[session.handover] ?? session.handover}
  </span>
  <span class="text-kecil angka">Sisa kuota {session.orders_left} pesanan</span>
  <span class="text-kecil angka">Sisa batas dana titipan {formatRupiah(session.trust_left)}</span>
  {#if session.rating}
    <span class="text-kecil angka">
      {ratingValue(session.rating.average_tenths)} dari {RATING_SCALE}, {session.rating.count} ulasan
    </span>
  {/if}
</li>
