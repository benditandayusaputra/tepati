import { gotoReady } from './hydration';
import type { Page } from '@playwright/test';

export class StoreDirectoryScreen {
  constructor(private readonly page: Page) {}

  async open(): Promise<void> {
    await gotoReady(this.page, '/cari/toko');
  }

  async search(text: string): Promise<void> {
    await this.page.getByLabel('Cari nama toko').fill(text);
    await this.page.getByRole('button', { name: 'Terapkan filter' }).click();
    await this.page.waitForURL(/[?&]q=/);
  }

  storeNames() {
    return this.page.getByRole('heading', { level: 3 });
  }

  async proposeTo(storeName: string): Promise<void> {
    await this.page.getByRole('button', { name: storeName, exact: true }).click();
    const detail = this.page.getByRole('dialog', { name: storeName });
    await detail.getByRole('link', { name: 'Ajukan kerja sama' }).click();
  }
}

export class ProposalScreen {
  constructor(private readonly page: Page) {}

  async includeProduct(name: string, prices: { retail: string; deposit: string }): Promise<void> {
    await this.page.getByRole('checkbox', { name }).check();
    await this.page.getByLabel(`Harga jual ${name}`).fill(prices.retail);
    await this.setDeposit(name, prices.deposit);
  }

  async setDeposit(name: string, deposit: string): Promise<void> {
    await this.page.getByLabel(`Harga setor ${name}`).fill(deposit);
  }

  async preview(): Promise<void> {
    await this.page.getByRole('button', { name: 'Pratinjau perjanjian' }).click();
  }

  async signAndSend(password: string): Promise<void> {
    await this.page.getByRole('button', { name: 'Tandatangani dan kirim' }).click();
    await confirmIdentity(this.page, password);
  }

  async counter(name: string, deposit: string, password: string): Promise<void> {
    await this.page.getByRole('button', { name: 'Tawar' }).click();
    await this.setDeposit(name, deposit);
    await this.page.getByRole('button', { name: 'Tandatangani tawaran' }).click();
    await confirmIdentity(this.page, password);
  }

  async accept(): Promise<void> {
    await this.page.getByRole('checkbox', { name: /Saya menerima penawaran ini/ }).check();
    await this.page.getByRole('button', { name: 'Terima dan tandatangani' }).click();
  }
}

export async function confirmIdentity(page: Page, password: string): Promise<void> {
  const dialog = page.getByRole('dialog', { name: 'Konfirmasi identitas' });
  await dialog.getByLabel('Kata sandi', { exact: true }).fill(password);
  await dialog.getByRole('button', { name: 'Konfirmasi', exact: true }).click();
}
