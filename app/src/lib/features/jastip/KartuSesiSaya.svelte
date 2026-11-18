<script lang="ts">
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import KemajuanSesi from './KemajuanSesi.svelte';
  import { SESSION_STATUS } from './labels';
  import type { SessionCardModel } from './sesi';

  interface Props {
    model: SessionCardModel;
  }

  let { model }: Props = $props();
  let session = $derived(model.session);
  const LINK = 'inline-flex min-h-11 items-center font-semibold';
</script>

<li class="flex flex-col gap-2 rounded-kartu bg-lembar p-4">
  <div class="flex flex-wrap items-start justify-between gap-2">
    <a href="/app/jastip/sesi/{session.id}" class="inline-flex min-h-11 items-center font-bold"
      >{session.title}</a
    >
    <Chip label={SESSION_STATUS[session.status] ?? session.status} />
  </div>
  <p class="text-kecil text-tinta-redup">
    Kode <span class="angka">{session.code}</span>. Batas pesan
    {formatDateTimeInZone(session.order_deadline, session.timezone)}
  </p>
  {#if model.progress}<KemajuanSesi session={model.progress} />{/if}
  <div class="mt-auto flex flex-wrap gap-x-4">
    <a href="/app/jastip/sesi/{session.id}" class={LINK}
      >Pesanan<span class="sr-only">&nbsp;{session.title}</span></a
    >
    {#if model.hasShopping}
      <a href="/app/jastip/sesi/{session.id}/belanja" class={LINK}
        >Belanja<span class="sr-only">&nbsp;{session.title}</span></a
      >
    {/if}
  </div>
</li>
