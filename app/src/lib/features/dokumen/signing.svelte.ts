import { invalidateAll } from '$app/navigation';
import { requestApi } from '#lib/features/akun/client.ts';
import { sha256Hex } from '#lib/domain/canonical.ts';

const STEP_UP_REQUIRED = 'STEP_UP_REQUIRED';

export class SigningState {
  isStatementAccepted = $state(false);
  isBusy = $state(false);
  needsStepUp = $state(false);
  error = $state('');
  message = $state('');

  async sign(documentID: string) {
    this.isBusy = true;
    this.error = '';
    const result = await requestApi('POST', `/documents/${documentID}/accept`, {
      statement_accepted: this.isStatementAccepted,
    });
    this.isBusy = false;
    if (result.ok) {
      this.message = 'Dokumen ditandatangani dan berlaku. PDF resmi sudah dibuat.';
      await invalidateAll();
      return;
    }
    if (result.error.code === STEP_UP_REQUIRED) {
      this.needsStepUp = true;
      return;
    }
    this.error = result.error.fields.statement ?? result.error.message;
  }
}

export async function isContentIntact(canonical: string, expectedHash: string): Promise<boolean> {
  return (await sha256Hex(canonical)) === expectedHash;
}
