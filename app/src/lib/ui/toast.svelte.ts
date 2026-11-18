import { durationOf, withoutToast, withToast, type ToastItem } from '#lib/domain/toast.ts';
import { getContext, setContext, untrack } from 'svelte';
import { SvelteMap } from 'svelte/reactivity';

const CONTEXT_KEY = Symbol('toasts');
const ANNOUNCE_EVENT = 'tepati:toast';
type ToastInput = Omit<ToastItem, 'id'>;

export function announceToast(input: ToastInput, target: EventTarget = document): void {
  target.dispatchEvent(new CustomEvent<ToastInput>(ANNOUNCE_EVENT, { detail: input }));
}

export class Toasts {
  items = $state<ToastItem[]>([]);
  #nextID = 1;
  #isPaused = false;
  #timers = new SvelteMap<number, ReturnType<typeof setTimeout>>();

  show(input: ToastInput): number {
    const item = { ...input, id: this.#nextID++ };
    this.items = untrack(() => withToast(this.items, item));
    this.#startTimer(item);
    return item.id;
  }

  dismiss(id: number): void {
    clearTimeout(untrack(() => this.#timers.get(id)));
    this.#timers.delete(id);
    this.items = untrack(() => withoutToast(this.items, id));
  }

  listen(target: EventTarget): () => void {
    const showAnnounced = (event: Event) => {
      if (event instanceof CustomEvent) this.show(event.detail as ToastInput);
    };
    target.addEventListener(ANNOUNCE_EVENT, showAnnounced);
    return () => target.removeEventListener(ANNOUNCE_EVENT, showAnnounced);
  }

  pause(): void {
    this.#isPaused = true;
    for (const timer of this.#timers.values()) clearTimeout(timer);
    this.#timers.clear();
  }

  resume(): void {
    this.#isPaused = false;
    for (const item of this.items) {
      if (!this.#timers.has(item.id)) this.#startTimer(item);
    }
  }

  #startTimer(item: ToastItem) {
    const duration = durationOf(item);
    if (duration === null || this.#isPaused) return;
    this.#timers.set(
      item.id,
      setTimeout(() => this.dismiss(item.id), duration),
    );
  }
}

export function provideToasts(): Toasts {
  return setContext(CONTEXT_KEY, new Toasts());
}

export function useToasts(): Toasts {
  return getContext<Toasts>(CONTEXT_KEY);
}
