import { defineConfig, devices } from '@playwright/test';
import { API_URL, APP_URL, apiTestEnv, appTestEnv } from './fixtures/env';

const isCI = Boolean(process.env.CI);
const isLive = Boolean(process.env.E2E_BASE_URL);
const SERVER_START_TIMEOUT_MS = 240_000;
const CAPTCHA_ROUND_TRIP_TIMEOUT_MS = 10_000;

function onlyTagged(project: string): RegExp {
  return new RegExp(`@${project}(?![\\w-])`);
}

export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: isCI,
  retries: isCI ? 2 : 0,
  expect: { timeout: CAPTCHA_ROUND_TRIP_TIMEOUT_MS },
  reporter: isCI
    ? [['html', { open: 'never' }], ['github']]
    : [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: APP_URL,
    locale: 'id-ID',
    timezoneId: 'Asia/Jakarta',
    serviceWorkers: 'block',
    trace: 'on-first-retry',
    video: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      grep: onlyTagged('chromium'),
      use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } },
    },
    {
      name: 'chromium-mobile',
      grep: onlyTagged('chromium-mobile'),
      use: { ...devices['Pixel 7'] },
    },
    { name: 'webkit-mobile', grep: onlyTagged('webkit-mobile'), use: { ...devices['iPhone 14'] } },
    {
      name: 'chromium-jam',
      grep: onlyTagged('jam'),
      dependencies: ['chromium', 'chromium-mobile', 'webkit-mobile'],
      workers: 1,
      use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } },
    },
    { name: 'firefox', grep: /@smoke/, use: { ...devices['Desktop Firefox'] } },
  ],
  webServer: isLive
    ? undefined
    : [
        {
          command: 'go run ./cmd/migrate && go run -tags testhooks ./cmd/api',
          cwd: '../api',
          url: `${API_URL}/health`,
          env: apiTestEnv,
          reuseExistingServer: !isCI,
          timeout: SERVER_START_TIMEOUT_MS,
        },
        {
          command: 'pnpm exec vite build --mode test && pnpm exec vite preview --mode test',
          cwd: '../app',
          url: APP_URL,
          env: appTestEnv,
          reuseExistingServer: !isCI,
          timeout: SERVER_START_TIMEOUT_MS,
        },
      ],
});
