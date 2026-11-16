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

export const apiTestEnv = readEnvFile('../../api/.env.test');
export const appTestEnv = readEnvFile('../../app/.env.test');
export const API_URL = `http://${apiTestEnv.HTTP_ADDR}`;
export const APP_URL =
  process.env.E2E_BASE_URL ?? apiTestEnv.APP_BASE_URL ?? 'http://localhost:4173';
export const DUMMY_CAPTCHA_TOKEN = 'XXXX.DUMMY.TOKEN.XXXX';
