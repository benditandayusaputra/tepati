import type { Page } from '@playwright/test';

export async function gotoReady(page: Page, path: string): Promise<void> {
  await page.goto(path);
  await page.waitForFunction(() => document.documentElement.dataset.hydrated === 'true');
}

export async function reloadReady(page: Page): Promise<void> {
  await page.evaluate(() => {
    delete document.documentElement.dataset.hydrated;
  });
  await page.reload();
  await page.waitForFunction(() => document.documentElement.dataset.hydrated === 'true');
}
