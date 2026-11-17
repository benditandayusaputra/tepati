import type { Page } from '@playwright/test';

export const TINY_PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAABgAAAAYCAIAAABvFaqvAAAAH0lEQVR4nGM4UaFBFcQwatCoQaMGjRo0atCoQQNvEADJUyouEUFhnwAAAABJRU5ErkJggg==',
  'base64',
);

export async function takePhoto(page: Page, label: string): Promise<void> {
  await page
    .getByLabel(label)
    .setInputFiles({ name: 'foto.png', mimeType: 'image/png', buffer: TINY_PNG });
  await page
    .getByRole('img', { name: /Foto bukti/ })
    .first()
    .waitFor();
}

export class WaybillScreen {
  constructor(private readonly page: Page) {}

  async open(partnershipID: string): Promise<void> {
    await this.page.goto(`/app/titipan/surat-jalan?mitra=${partnershipID}`);
  }

  async addUnits(productName: string, count: number): Promise<void> {
    const plus = this.page.getByRole('button', { name: `Tambah Jumlah ${productName}` });
    for (let index = 0; index < count; index++) await plus.click();
  }

  async sendByCourier(courierName: string): Promise<void> {
    await this.page.getByRole('radio', { name: 'Kurir atau ojek daring' }).check();
    await this.page.getByLabel('Nama kurir').fill(courierName);
    await takePhoto(this.page, 'Ambil foto kirim');
    await this.page.getByRole('button', { name: 'Kirim Surat Jalan' }).click();
  }

  async markArrivedFromCourier(): Promise<void> {
    await this.page.getByRole('checkbox', { name: 'Foto serah terima dari kurir' }).check();
    await takePhoto(this.page, 'Ambil foto tiba');
    await this.page.getByRole('button', { name: 'Tandai tiba' }).click();
  }
}

export class ReceiptScreen {
  constructor(private readonly page: Page) {}

  async open(dropID: string): Promise<void> {
    await this.page.goto(`/app/titipan/${dropID}/terima`);
  }

  async receiveShort(productName: string, missing: number, condition: string): Promise<void> {
    const minus = this.page.getByRole('button', { name: `Kurangi Diterima ${productName}` });
    for (let index = 0; index < missing; index++) await minus.click();
    await this.page.getByLabel(`Kondisi ${productName}`).selectOption({ label: condition });
    await takePhoto(this.page, 'Ambil foto terima');
    await this.page.getByRole('button', { name: 'Simpan bukti terima' }).click();
  }
}
