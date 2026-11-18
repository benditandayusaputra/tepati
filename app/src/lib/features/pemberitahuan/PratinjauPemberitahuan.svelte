<script lang="ts">
  import { safeReturnPath } from '#lib/domain/return-path.ts';
  import type { AppNotification } from '#lib/features/titip/records.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import { INBOX_PATH } from './inbox.ts';
  import { notificationIconOf, relativeTimeOf } from './preview.ts';
  import { markOpenedRead } from './read.ts';

  interface Props {
    id: string;
    items: AppNotification[];
    unread: number;
    isOpen: boolean;
  }

  let { id, items, unread, isOpen = $bindable(false) }: Props = $props();
  let panel: HTMLElement | undefined = $state();
  let now = $state(Date.now());

  function toggled(event: ToggleEvent) {
    isOpen = event.newState === 'open';
    if (isOpen) now = Date.now();
  }

  function open(item: AppNotification) {
    markOpenedRead(item);
    panel?.hidePopover();
  }

  const ROW_CLASS =
    'flex min-h-11 w-full items-start gap-3 rounded-kontrol px-3 py-2.5 text-tinta no-underline hover:bg-kanvas';
</script>

<div
  {id}
  bind:this={panel}
  popover
  ontoggle={toggled}
  class="inset-auto top-[68px] right-3 m-0 w-[min(380px,calc(100vw-24px))] rounded-kartu border border-garis-tipis bg-lembar p-2 text-tinta shadow-angkat"
>
  <div class="flex items-baseline justify-between gap-3 px-3 pt-2 pb-2">
    <h2 class="font-bold">Pemberitahuan</h2>
    <p class="text-kecil text-tinta-redup angka">
      {unread > 0 ? `${unread} belum dibaca` : 'Semua sudah dibaca'}
    </p>
  </div>
  {#if items.length === 0}
    <p class="px-3 py-4 text-kecil text-tinta-redup">Belum ada pemberitahuan.</p>
  {:else}
    <ul class="flex flex-col gap-0.5">
      {#each items as item (item.id)}
        {@const isUnread = !item.read_at}
        <li>
          <a
            href={safeReturnPath(item.link)}
            onclick={() => open(item)}
            class="{ROW_CLASS} {isUnread ? 'bg-karbon-lembut' : ''}"
          >
            <span
              class="flex size-9 flex-none items-center justify-center rounded-ikon border border-garis-tipis bg-lembar text-karbon"
            >
              <Ikon name={notificationIconOf(item.type)} size={18} />
            </span>
            <span class="flex min-w-0 flex-1 flex-col">
              <span class="line-clamp-2 {isUnread ? 'font-bold' : 'font-semibold'}">
                {item.title}
              </span>
              <span class="text-[13px] leading-[18px] text-tinta-redup">
                {relativeTimeOf(item.created_at, now)}{isUnread ? ', belum dibaca' : ''}
              </span>
            </span>
            {#if isUnread}
              <span aria-hidden="true" class="mt-2 size-2.5 flex-none rounded-full bg-karbon"
              ></span>
            {/if}
          </a>
        </li>
      {/each}
    </ul>
  {/if}
  <div class="mt-2 border-t border-garis-tipis pt-2">
    <a
      href={INBOX_PATH}
      onclick={() => panel?.hidePopover()}
      class="flex min-h-11 items-center justify-center rounded-kontrol font-bold text-karbon no-underline hover:bg-kanvas"
    >
      Lihat semua pemberitahuan
    </a>
  </div>
</div>
