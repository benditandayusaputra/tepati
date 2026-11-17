import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

function readEnvFile(relativePath: string): Record<string, string> {
  const path = fileURLToPath(new URL(relativePath, import.meta.url));
  return Object.fromEntries(
    readFileSync(path, 'utf8')
      .split(/\r?\n/)
      .filter((line) => line.includes('='))
      .map((line) => [line.slice(0, line.indexOf('=')), line.slice(line.indexOf('=') + 1)]),
  );
}

const apiAddressOverride = process.env.E2E_API_ADDR;

export const apiTestEnv: Record<string, string> = {
  ...readEnvFile('../../api/.env.test'),
  ...(apiAddressOverride ? { HTTP_ADDR: apiAddressOverride } : {}),
};
export const appTestEnv: Record<string, string> = {
  ...readEnvFile('../../app/.env.test'),
  ...(apiAddressOverride ? { API_URL: `http://${apiAddressOverride}` } : {}),
};
export const API_URL = `http://${apiTestEnv.HTTP_ADDR}`;
export const APP_URL =
  process.env.E2E_BASE_URL ?? apiTestEnv.APP_BASE_URL ?? 'http://localhost:4173';
export const DUMMY_CAPTCHA_TOKEN = 'XXXX.DUMMY.TOKEN.XXXX';
