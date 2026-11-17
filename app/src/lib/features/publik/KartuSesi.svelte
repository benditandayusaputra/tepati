<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import { HANDOVERS, feeLabel } from '#lib/features/jastip/labels.ts';
  import type { JastipSession } from '#lib/features/jastip/types.ts';

  let { session }: { session: JastipSession } = $props();
</script>

<li class="flex flex-col gap-1 rounded-kartu bg-lembar p-4">
  <a href="/jastip/{session.code}" class="text-besar font-bold">{session.title}</a>
  <span class="text-kecil text-tinta-redup">Oleh {session.jastiper_name}</span>
  <span class="text-kecil">
    Batas pesan {formatDateTimeInZone(session.order_deadline, session.timezone)}
  </span>
  <span class="text-kecil">
    Upah {feeLabel(session)}, {HANDOVERS[session.handover] ?? session.handover}
  </span>
</li>
