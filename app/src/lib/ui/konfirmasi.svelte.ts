import { getContext, setContext } from 'svelte';

const CONTEXT_KEY = Symbol('konfirmasi');
const DEFAULT_CANCEL_LABEL = 'Batal';

export type ConfirmTone = 'biasa' | 'bahaya';

export interface ConfirmRequest {
  title: string;
  message: string;
  confirmLabel: string;
  cancelLabel?: string;
  tone?: ConfirmTone;
}

export type ConfirmPrompt = Required<ConfirmRequest>;

export class Confirmation {
  current = $state<ConfirmPrompt | null>(null);
  #resolve: ((isConfirmed: boolean) => void) | null = null;

  ask(request: ConfirmRequest): Promise<boolean> {
    this.#settle(false);
    this.current = { cancelLabel: DEFAULT_CANCEL_LABEL, tone: 'bahaya', ...request };
    return new Promise((resolve) => (this.#resolve = resolve));
  }

  answer(isConfirmed: boolean): void {
    this.current = null;
    this.#settle(isConfirmed);
  }

  async runAfterConfirm(request: ConfirmRequest, task: () => unknown): Promise<void> {
    if (await this.ask(request)) await task();
  }

  submitAfterConfirm(request: ConfirmRequest): (event: SubmitEvent) => Promise<void> {
    return async (event) => {
      event.preventDefault();
      const form = event.currentTarget;
      if (!(form instanceof HTMLFormElement)) return;
      if (await this.ask(request)) form.submit();
    };
  }

  #settle(isConfirmed: boolean) {
    const resolve = this.#resolve;
    this.#resolve = null;
    resolve?.(isConfirmed);
  }
}

export function provideConfirmation(): Confirmation {
  return setContext(CONTEXT_KEY, new Confirmation());
}

export function useConfirmation(): Confirmation {
  return getContext<Confirmation>(CONTEXT_KEY);
}
