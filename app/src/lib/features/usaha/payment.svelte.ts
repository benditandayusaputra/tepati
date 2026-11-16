import { invalidateAll } from '$app/navigation';
import { requestApi, type Result } from '#lib/features/akun/client.ts';

const STEP_UP_REQUIRED = 'STEP_UP_REQUIRED';

export interface PaymentDraft {
  method: string;
  bank_name: string;
  account_number: string;
  account_holder: string;
  qris_file_id: string | null;
  note: string;
}

type PendingAction = () => Promise<Result<unknown>>;

export class PaymentState {
  message = $state('');
  error = $state('');
  fieldErrors: Record<string, string> = $state({});
  isBusy = $state(false);
  needsStepUp = $state(false);
  private pending: { action: PendingAction; success: string } | null = null;

  add(draft: PaymentDraft) {
    return this.run(
      () => requestApi('POST', '/orgs/mine/payment-methods', draft),
      'Cara bayar ditambahkan. Pemilik menerima email pemberitahuan.',
    );
  }

  remove(id: string) {
    return this.run(
      () => requestApi('DELETE', `/orgs/mine/payment-methods/${id}`),
      'Cara bayar dihapus.',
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
    this.fieldErrors = {};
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
    this.fieldErrors = result.error.fields;
  }
}
