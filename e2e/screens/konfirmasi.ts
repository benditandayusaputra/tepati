import { expect, type Page } from '@playwright/test';
import { takePhoto } from './titipan';

export class StoreDropScreen {
  constructor(private readonly page: Page) {}

  async open(partnershipID: string): Promise<void> {
    await this.page.goto(`/app/titipan/baru?mitra=${partnershipID}`);
  }

  async prepare(productName: string, units: number): Promise<void> {
    await takePhoto(this.page, 'Ambil foto barang');
    const plus = this.page.getByRole('button', { name: `Tambah Jumlah ${productName}` });
    for (let index = 0; index < units; index++) await plus.click();
  }

  async challengeImage(): Promise<Buffer> {
    await this.page.getByRole('button', { name: 'Minta konfirmasi langsung' }).click();
    return this.page.getByRole('img', { name: 'QR tantangan' }).screenshot();
  }

  async saveWithCode(code: string): Promise<void> {
    await this.page.getByLabel('Kode balasan 8 angka').fill(code);
    await this.page.getByRole('button', { name: 'Simpan dengan kode' }).click();
  }
}

export class ScanScreen {
  constructor(private readonly page: Page) {}

  async open(): Promise<void> {
    await this.page.goto('/app/pindai');
    await expect(this.page.getByText('Kunci konfirmasi siap di perangkat ini.')).toBeVisible();
  }

  async scan(image: Buffer): Promise<void> {
    await this.page
      .getByLabel('Pindai dari foto')
      .setInputFiles({ name: 'qr.png', mimeType: 'image/png', buffer: image });
  }

  async approve(): Promise<string> {
    await this.page.getByRole('button', { name: 'Sesuai', exact: true }).click();
    const code = this.page.getByLabel('Kode balasan', { exact: true });
    await expect(code).toHaveText(/^\s*\d{8}\s*$/);
    return ((await code.textContent()) ?? '').trim();
  }
}
