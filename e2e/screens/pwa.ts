import type { Page } from '@playwright/test';
import { gotoReady } from './hydration';
import { TINY_PNG } from './titipan';

export async function waitForServiceWorker(page: Page): Promise<void> {
  await gotoReady(page, '/app');
  await page.waitForFunction(() => navigator.serviceWorker.controller !== null);
}

export async function manifestName(page: Page): Promise<string> {
  const response = await page.request.get('/manifest.webmanifest');
  return ((await response.json()) as { name: string }).name;
}

export class OfflineReceiptScreen {
  constructor(private readonly page: Page) {}

  async takePhotoWithoutSignal(): Promise<void> {
    await this.page
      .getByLabel('Ambil foto terima')
      .setInputFiles({ name: 'foto.png', mimeType: 'image/png', buffer: TINY_PNG });
    await this.page.getByText(/tersimpan di HP, diunggah saat sinyal kembali/).waitFor();
  }

  async save(): Promise<void> {
    await this.page.getByRole('button', { name: 'Simpan bukti terima' }).click();
  }
}
