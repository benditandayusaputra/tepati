import type { Page } from '@playwright/test';

export interface BusinessRegistration {
  typeLabel: 'Toko' | 'Penitip' | 'Jastiper';
  name: string;
  provinceName: string;
  cityName: string;
}

export class RegisterBusinessScreen {
  constructor(private readonly page: Page) {}

  async open(): Promise<void> {
    await this.page.goto('/app/usaha/baru');
  }

  async register(business: BusinessRegistration): Promise<void> {
    await this.page.getByRole('radio', { name: new RegExp(`^${business.typeLabel}`) }).check();
    await this.page.getByLabel('Nama usaha').fill(business.name);
    await this.page.getByLabel('Deskripsi singkat').fill('Kue basah buatan rumah.');
    await this.page.getByLabel('Nomor WhatsApp usaha').fill('0812 3456 7890');
    await this.page.getByLabel('Alamat').fill('Jl. Pandanaran No. 10');
    await this.page.getByLabel('Provinsi').selectOption({ label: business.provinceName });
    await this.page.getByLabel('Kota atau kabupaten').selectOption({ label: business.cityName });
    await this.page.getByLabel('Kecamatan').fill('Semarang Tengah');
    await this.page.getByRole('button', { name: 'Simpan usaha' }).click();
  }
}
