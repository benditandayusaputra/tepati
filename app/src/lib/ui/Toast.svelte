<script lang="ts">
  import type { ToastAction, ToastTone } from '#lib/domain/toast.ts';
  import { flushSync } from 'svelte';
  import type { Attachment } from 'svelte/attachments';
  import { on } from 'svelte/events';
  import Ikon from './Ikon.svelte';
  import { useToasts } from './toast.svelte.ts';

  const toasts = useToasts();
  const CLOSE_LABEL = 'Tutup pemberitahuan';

  const EDGE: Record<ToastTone, string> = {
    info: 'border-karbon-lembut',
    berhasil: 'border-hijau-lembut',
    gagal: 'border-salinan-jual',
  };
  const ACTION_CLASS =
    'inline-flex min-h-11 min-w-11 items-center justify-center font-bold text-lembar underline focus-visible:outline-lembar';

  let region: HTMLElement | undefined;
  let returnFocus: HTMLElement | null = null;
  let isHovered = false;
  let hasFocus = false;

  const holdWhileUsed: Attachment<HTMLElement> = (element) => {
    region = element;
    const removers = [
      on(element, 'mouseenter', pointerEntered),
      on(element, 'mouseleave', pointerLeft),
      on(element, 'focusin', focusEntered),
      on(element, 'focusout', focusLeft),
    ];
    return () => removers.forEach((remove) => remove());
  };

  function pointerEntered() {
    isHovered = true;
    syncPause();
  }

  function pointerLeft() {
    isHovered = false;
    syncPause();
  }

  function focusEntered(event: FocusEvent) {
    if (!hasFocus && event.relatedTarget instanceof HTMLElement) returnFocus = event.relatedTarget;
    hasFocus = true;
    syncPause();
  }

  function focusLeft(event: FocusEvent) {
    hasFocus = isInRegion(event.relatedTarget);
    syncPause();
  }

  function syncPause() {
    if (isHovered || hasFocus) toasts.pause();
    else toasts.resume();
  }

  function isInRegion(target: EventTarget | null): boolean {
    return target instanceof Node && (region?.contains(target) ?? false);
  }

  function close(id: number) {
    const hadFocus = isInRegion(document.activeElement);
    toasts.dismiss(id);
    if (!hadFocus) return;
    flushSync();
    const nextClose = region?.querySelector<HTMLElement>(`[aria-label="${CLOSE_LABEL}"]`);
    (nextClose ?? returnFocus)?.focus();
    hasFocus = isInRegion(document.activeElement);
    syncPause();
  }

  function select(id: number, action: ToastAction) {
    action.onSelect?.();
    close(id);
  }
</script>

<div
  aria-live="polite"
  class="pointer-events-none fixed inset-x-4 bottom-24 z-50 flex flex-col gap-2 laptop:inset-x-auto laptop:right-6 laptop:bottom-6 laptop:w-[400px]"
  {@attach holdWhileUsed}
>
  {#each toasts.items as item (item.id)}
    <div
      class="pointer-events-auto flex items-start gap-3 rounded-kartu border-l-4 bg-tinta p-4 text-lembar shadow-lembar {EDGE[
        item.tone
      ]}"
    >
      <p class="flex-1 self-center">{item.message}</p>
      {#if item.action?.href}
        {@const action = item.action}
        <a href={action.href} class={ACTION_CLASS} onclick={() => select(item.id, action)}>
          {action.label}
        </a>
      {:else if item.action}
        {@const action = item.action}
        <button type="button" class={ACTION_CLASS} onclick={() => select(item.id, action)}>
          {action.label}
        </button>
      {/if}
      <button
        type="button"
        aria-label={CLOSE_LABEL}
        class="-my-2 -mr-2 inline-flex min-h-11 min-w-11 flex-none items-center justify-center rounded-kontrol focus-visible:outline-lembar"
        onclick={() => close(item.id)}
      >
        <Ikon name="tutup" />
      </button>
    </div>
  {/each}
</div>
