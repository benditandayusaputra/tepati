<script lang="ts">
  import { safeReturnPath } from '#lib/domain/return-path.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import type { AppNotification } from '#lib/features/titip/records.ts';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    item: AppNotification;
    timezone: string;
    isBusy: boolean;
    onOpen: (item: AppNotification) => void;
    onMarkRead: (item: AppNotification) => void;
  }

  let { item, timezone, isBusy, onOpen, onMarkRead }: Props = $props();
  let isUnread = $derived(!item.read_at);
  let isUrgent = $derived(item.urgency === 'URGENT');
</script>

<li
  class="flex flex-col gap-2 rounded-kontrol border-l-4 p-3.5 hp:flex-row hp:items-start hp:gap-4 {isUnread
    ? 'bg-karbon-lembut'
    : 'bg-lembar'} {isUrgent ? 'border-cap-merah' : 'border-transparent'}"
>
  <a
    href={safeReturnPath(item.link)}
    onclick={() => onOpen(item)}
    class="grid min-h-11 min-w-0 flex-1 grid-cols-[minmax(0,1fr)] gap-1 rounded-kontrol text-tinta no-underline hp:grid-cols-[minmax(0,1fr)_auto] hp:gap-x-4"
  >
    <span class="flex min-w-0 flex-col gap-1">
      <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
        <span class={isUnread ? 'font-bold' : 'font-semibold'}>{item.title}</span>
        {#if isUrgent}
          <span class="text-[13px] leading-[18px] font-bold text-cap-merah">Mendesak</span>
        {/if}
      </span>
      {#if item.body}<span class="line-clamp-2 text-kecil text-tinta-redup">{item.body}</span>{/if}
    </span>
    <span class="text-[13px] leading-[18px] text-tinta-redup angka hp:text-right">
      {formatDateTimeInZone(item.created_at, timezone)}{isUnread ? ', belum dibaca' : ''}
    </span>
  </a>
  {#if isUnread}
    <Tombol
      variant="garis"
      class="self-start"
      aria-label="Tandai dibaca: {item.title}"
      {isBusy}
      onclick={() => onMarkRead(item)}
    >
      Tandai dibaca
    </Tombol>
  {/if}
</li>
