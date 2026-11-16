import { invalidateAll } from '$app/navigation';
import { requestApi, type Result } from './client';
import { registerPasskey } from './passkey';

const STEP_UP_REQUIRED = 'STEP_UP_REQUIRED';

type PendingAction = () => Promise<Result<null>>;

export class SecurityState {
  message = $state('');
  error = $state('');
  isBusy = $state(false);
  needsStepUp = $state(false);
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

  private async run(action: PendingAction, success: string) {
    this.isBusy = true;
    this.message = '';
    this.error = '';
    const result = await action();
    this.isBusy = false;
    if (result.ok) {
      this.message = success;
      await invalidateAll();
      return;
    }
    if (result.error.code === STEP_UP_REQUIRED) {
      this.pending = { action, success };
      this.needsStepUp = true;
      return;
    }
    this.error = result.error.message;
  }
}
