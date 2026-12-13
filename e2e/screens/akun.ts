import { expect, type Page } from '@playwright/test';
import { gotoReady } from './hydration';

export interface Registration {
  fullName: string;
  email: string;
  password: string;
  whatsApp: string;
}

export class RegisterScreen {
  constructor(private readonly page: Page) {}

  async open(): Promise<void> {
    await this.page.goto('/daftar');
  }

  async register(registration: Registration): Promise<void> {
    await this.page.getByLabel('Nama lengkap').fill(registration.fullName);
    await this.page.getByLabel('Email').fill(registration.email);
    await this.page.getByLabel('Kata sandi', { exact: true }).fill(registration.password);
    await this.page.getByLabel('Nomor WhatsApp').fill(registration.whatsApp);
    await this.page.getByLabel(/Saya menyetujui/).check();
    const submit = this.page.getByRole('button', { name: 'Daftar' });
    await expect(submit).toBeEnabled();
    await submit.press('Enter');
  }
}

export class LoginScreen {
  constructor(private readonly page: Page) {}

  async open(): Promise<void> {
    await this.page.goto('/masuk');
  }

  async loginWithPassword(email: string, password: string): Promise<void> {
    await this.page.getByLabel('Email').fill(email);
    await this.page.getByLabel('Kata sandi', { exact: true }).fill(password);
    await this.page.getByRole('button', { name: 'Masuk', exact: true }).click();
  }

  async loginWithPasskey(): Promise<void> {
    await this.page.getByRole('button', { name: 'Masuk dengan passkey' }).click();
  }
}

export interface DeliveryAddressInput {
  label: string;
  recipient: string;
  phone: string;
  address: string;
  provinceName: string;
  cityName: string;
}

export class AccountScreen {
  constructor(private readonly page: Page) {}

  async open(): Promise<void> {
    await this.page.goto('/app/pengaturan');
  }

  async saveProfile(profile: { fullName: string; whatsApp: string }): Promise<void> {
    await this.page.getByRole('button', { name: 'Edit profil' }).click();
    await this.page.getByLabel('Nama lengkap').fill(profile.fullName);
    await this.page.getByLabel('Nomor WhatsApp').fill(profile.whatsApp);
    await this.page.getByRole('button', { name: 'Simpan profil' }).click();
  }

  async addAddress(address: DeliveryAddressInput): Promise<void> {
    await this.page.getByRole('button', { name: 'Tambah alamat' }).click();
    const dialog = this.page.getByRole('dialog', { name: 'Tambah alamat kirim' });
    await dialog.getByLabel('Nama alamat').fill(address.label);
    await dialog.getByLabel('Nama penerima').fill(address.recipient);
    await dialog.getByLabel('Nomor HP penerima').fill(address.phone);
    await dialog.getByLabel('Alamat lengkap').fill(address.address);
    await dialog.getByLabel('Provinsi').selectOption({ label: address.provinceName });
    await dialog.getByLabel('Kota atau kabupaten').selectOption({ label: address.cityName });
    await dialog.getByRole('button', { name: 'Simpan alamat' }).click();
  }

  async requestEmailChange(email: string): Promise<void> {
    await this.page.getByRole('button', { name: 'Ganti email' }).click();
    const dialog = this.page.getByRole('dialog', { name: 'Ganti email' });
    await dialog.getByLabel('Email baru').fill(email);
    await dialog.getByRole('button', { name: 'Kirim tautan' }).click();
  }

  async logout(): Promise<void> {
    await gotoReady(this.page, '/app/pengaturan');
    await this.page.getByRole('main').getByRole('button', { name: 'Keluar', exact: true }).click();
    await this.page
      .getByRole('dialog', { name: 'Keluar dari akun?' })
      .getByRole('button', { name: 'Keluar', exact: true })
      .click();
  }
}

export class VerifyEmailScreen {
  constructor(private readonly page: Page) {}

  async verify(path: string): Promise<void> {
    await this.page.goto(path);
    await this.page.getByRole('button', { name: 'Verifikasi email' }).click();
  }
}

export class SecurityScreen {
  constructor(private readonly page: Page) {}

  async open(): Promise<void> {
    await gotoReady(this.page, '/app/pengaturan/keamanan');
  }

  async addPasskey(name: string): Promise<void> {
    await this.page.getByLabel('Nama passkey baru').fill(name);
    await this.page.getByRole('button', { name: 'Tambah passkey' }).click();
  }

  async confirmIdentityWithPassword(password: string): Promise<void> {
    const dialog = this.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    await dialog.getByLabel('Kata sandi', { exact: true }).fill(password);
    await dialog.getByRole('button', { name: 'Konfirmasi', exact: true }).click();
  }

  async confirmIdentityWithPasskey(): Promise<void> {
    const dialog = this.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    await dialog.getByRole('button', { name: 'Konfirmasi dengan passkey' }).click();
  }

  async changePassword(current: string, next: string): Promise<void> {
    await this.page.getByLabel('Kata sandi saat ini').fill(current);
    await this.page.getByLabel('Kata sandi baru', { exact: true }).fill(next);
    await this.page.getByLabel('Ulangi kata sandi baru').fill(next);
    await this.page.getByRole('button', { name: 'Ganti kata sandi' }).click();
  }

  async deletePasskey(name: string): Promise<void> {
    await this.page.getByRole('button', { name: `Hapus ${name}` }).click();
    await this.page
      .getByRole('dialog', { name: `Hapus passkey ${name}?` })
      .getByRole('button', { name: 'Hapus passkey' })
      .click();
  }

  async logoutEverywhere(): Promise<void> {
    const name = 'Keluar dari semua perangkat';
    await this.page.getByRole('main').getByRole('button', { name }).click();
    await this.page
      .getByRole('dialog', { name: `${name}?` })
      .getByRole('button', { name })
      .click();
  }
}

export class ChangeEmailScreen {
  constructor(private readonly page: Page) {}

  async confirm(path: string): Promise<void> {
    await this.page.goto(path);
    await this.page.getByRole('button', { name: 'Pakai email ini' }).click();
  }
}
