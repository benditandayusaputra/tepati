import type { Page } from '@playwright/test';

export async function openFromMenu(page: Page, label: string): Promise<void> {
  await page
    .getByRole('navigation', { name: 'Navigasi utama' })
    .getByRole('link', { name: label, exact: true })
    .click();
}
