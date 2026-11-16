import { requestApi, type ApiError, type Result } from './client';

interface CeremonyOptions<T> {
  options: T;
}

const CANCELLED: ApiError = {
  code: 'PASSKEY_CANCELLED',
  message:
    'Passkey dibatalkan atau tidak tersedia di perangkat ini. Coba lagi, atau pakai kata sandi.',
  fields: {},
};

export function isPasskeySupported(): boolean {
  return (
    typeof window !== 'undefined' &&
    'PublicKeyCredential' in window &&
    typeof PublicKeyCredential.parseCreationOptionsFromJSON === 'function'
  );
}

export async function isPasskeyAutofillAvailable(): Promise<boolean> {
  if (!isPasskeySupported() || !PublicKeyCredential.isConditionalMediationAvailable) return false;
  return PublicKeyCredential.isConditionalMediationAvailable();
}

export async function registerPasskey(name: string): Promise<Result<null>> {
  const ceremony = await requestApi<CeremonyOptions<PublicKeyCredentialCreationOptionsJSON>>(
    'POST',
    '/auth/passkeys/options',
  );
  if (!ceremony.ok) return ceremony;
  const publicKey = PublicKeyCredential.parseCreationOptionsFromJSON(ceremony.value.options);
  const credential = await createCredential(publicKey);
  if (!credential) return { ok: false, error: CANCELLED };
  return requestApi<null>('POST', '/auth/passkeys', { name, credential: credential.toJSON() });
}

export async function loginWithPasskey(signal?: AbortSignal): Promise<Result<null>> {
  const assertion = await requestAssertion('/auth/passkeys/login/options', signal);
  if (!assertion.ok) return assertion;
  return requestApi<null>('POST', '/auth/passkeys/login', { credential: assertion.value });
}

export async function confirmIdentityWithPasskey(): Promise<Result<null>> {
  const assertion = await requestAssertion('/auth/step-up/passkey/options');
  if (!assertion.ok) return assertion;
  return requestApi<null>('POST', '/auth/step-up/passkey', { credential: assertion.value });
}

async function requestAssertion(path: string, signal?: AbortSignal): Promise<Result<unknown>> {
  const ceremony = await requestApi<CeremonyOptions<PublicKeyCredentialRequestOptionsJSON>>(
    'POST',
    path,
  );
  if (!ceremony.ok) return ceremony;
  const publicKey = PublicKeyCredential.parseRequestOptionsFromJSON(ceremony.value.options);
  const mediation: CredentialMediationRequirement | undefined = signal ? 'conditional' : undefined;
  const credential = await getCredential({ publicKey, signal, mediation });
  if (!credential) return { ok: false, error: CANCELLED };
  return { ok: true, value: credential.toJSON() };
}

async function createCredential(
  publicKey: PublicKeyCredentialCreationOptions,
): Promise<PublicKeyCredential | null> {
  try {
    return (await navigator.credentials.create({ publicKey })) as PublicKeyCredential | null;
  } catch {
    return null;
  }
}

async function getCredential(
  options: CredentialRequestOptions,
): Promise<PublicKeyCredential | null> {
  try {
    return (await navigator.credentials.get(options)) as PublicKeyCredential | null;
  } catch {
    return null;
  }
}

export async function confirmIdentityWithPassword(password: string): Promise<Result<null>> {
  return requestApi<null>('POST', '/auth/step-up/password', { password });
}
