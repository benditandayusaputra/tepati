import { goto, invalidateAll } from '$app/navigation';
import { isPasskeyAutofillAvailable, isPasskeySupported, loginWithPasskey } from './passkey';

export class PasskeyLoginState {
  isSupported = $state(false);
  isBusy = $state(false);
  error = $state('');
  private autofill: AbortController | null = null;

  constructor(private readonly returnPath: () => string) {}

  async start() {
    this.isSupported = isPasskeySupported();
    if (!(await isPasskeyAutofillAvailable())) return;
    this.autofill = new AbortController();
    const result = await loginWithPasskey(this.autofill.signal);
    if (result.ok) await this.enter();
  }

  stop() {
    this.autofill?.abort();
    this.autofill = null;
  }

  async loginWithButton() {
    this.stop();
    this.isBusy = true;
    this.error = '';
    const result = await loginWithPasskey();
    this.isBusy = false;
    if (!result.ok) {
      this.error = result.error.message;
      return;
    }
    await this.enter();
  }

  private async enter() {
    await invalidateAll();
    await goto(this.returnPath());
  }
}
