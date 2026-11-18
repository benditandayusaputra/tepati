import { invalidateAll } from '$app/navigation';
import { requestApi } from '#lib/features/akun/client.ts';
import { announceActionDone } from '#lib/features/pwa/pwa.svelte.ts';
import { announceToast } from '#lib/ui/toast.svelte.ts';

const STEP_UP_REQUIRED = 'STEP_UP_REQUIRED';

export interface ActionRequest<T> {
  method: 'POST' | 'PUT' | 'DELETE';
  path: string;
  body?: unknown;
  success?: string;
  onDone?: (value: T) => void | Promise<void>;
}

export class ActionState {
  isBusy = $state(false);
  error = $state('');
  code = $state('');
  fields = $state<Record<string, string>>({});
  message = $state('');
  needsStepUp = $state(false);
  #pending: (() => Promise<void>) | null = null;

  async run<T>(request: ActionRequest<T>): Promise<boolean> {
    this.isBusy = true;
    this.error = '';
    this.code = '';
    this.fields = {};
    const result = await requestApi<T>(request.method, request.path, request.body);
    this.isBusy = false;
    if (result.ok) {
      this.message = request.success ?? '';
      if (this.message) announceToast({ tone: 'berhasil', message: this.message });
      announceActionDone();
      if (request.onDone) await request.onDone(result.value);
      await invalidateAll();
      return true;
    }
    if (result.error.code === STEP_UP_REQUIRED) {
      this.#pending = async () => {
        await this.run(request);
      };
      this.needsStepUp = true;
      return false;
    }
    this.error = result.error.message;
    this.code = result.error.code;
    this.fields = result.error.fields;
    return false;
  }

  resume() {
    const pending = this.#pending;
    this.#pending = null;
    if (pending) void pending();
  }
}

export function idempotencyKey(): string {
  return crypto.randomUUID();
}
