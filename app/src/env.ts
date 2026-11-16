import { defineEnvVars } from '@sveltejs/kit/env';

const MIN_SECRET_LENGTH = 32;
const KNOWN_ENVIRONMENTS = ['development', 'test', 'production'];

function required(name: string) {
  return (value: string | undefined): string => {
    if (!value) throw new Error(`${name} wajib diisi`);
    return value;
  };
}

function secret(name: string) {
  return (value: string | undefined): string => {
    if (!value || value.length < MIN_SECRET_LENGTH) {
      throw new Error(`${name} minimal ${MIN_SECRET_LENGTH} karakter`);
    }
    return value;
  };
}

function environment(value: string | undefined): string {
  const resolved = value ?? 'production';
  if (!KNOWN_ENVIRONMENTS.includes(resolved)) throw new Error(`APP_ENV tidak dikenal: ${resolved}`);
  return resolved;
}

export const variables = defineEnvVars({
  API_URL: {
    schema: required('API_URL'),
    description: 'Alamat API Go, misalnya http://127.0.0.1:8081',
  },
  PROXY_SECRET: { schema: secret('PROXY_SECRET'), description: 'Kunci HMAC bersama proxy dan API' },
  TURNSTILE_SITE_KEY: {
    public: true,
    schema: required('TURNSTILE_SITE_KEY'),
    description: 'Kunci situs Cloudflare Turnstile',
  },
  APP_ENV: { public: true, schema: environment, description: 'development, test, atau production' },
});
