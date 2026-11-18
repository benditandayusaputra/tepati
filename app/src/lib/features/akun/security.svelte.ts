import { invalidateAll } from '$app/navigation';
import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
import { useToasts } from '#lib/ui/toast.svelte.ts';
import { requestApi, type Result } from './client';
import { registerPasskey } from './passkey';

const STEP_UP_REQUIRED = 'STEP_UP_REQUIRED';

type PendingAction = () => Promise<Result<null>>;

export class SecurityState {
  error = $state('');
  isBusy = $state(false);
  needsStepUp = $state(false);
  #toasts = useToasts();
  private pending: { action: PendingAction; success: string } | null = null;

  addPasskey(name: string) {
    return this.run(() => registerPasskey(name), 'Passkey ditambahkan.');
  }

  deletePasskey(id: string) {
    return this.run(() => requestApi<null>('DELETE', `/auth/passkeys/${id}`), 'Passkey dihapus.');
  }

  renamePasskey(id: string, name: string) {
    return this.run(
      () => requestApi<null>('PATCH', `/auth/passkeys/${id}`, { name }),
      'Nama passkey diganti.',
    );
  }

  async resumeAfterStepUp() {
    const pending = this.pending;
    this.pending = null;
    if (pending) await this.run(pending.action, pending.success);
  }

  private async run(action: PendingAction, success: string): Promise<boolean> {
    this.isBusy = true;
    this.error = '';
    const result = await action();
    this.isBusy = false;
    if (result.ok) {
      this.#toasts.show({ tone: 'berhasil', message: success });
      await invalidateAll();
      return true;
    }
    if (result.error.code === STEP_UP_REQUIRED) {
      this.pending = { action, success };
      this.needsStepUp = true;
      return false;
    }
    if (isServerFailure(result.error)) {
      this.#toasts.show(retryToast(result.error.message, () => void this.run(action, success)));
      return false;
    }
    this.error = result.error.message;
    return false;
  }
}
