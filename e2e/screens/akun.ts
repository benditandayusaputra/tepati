import { expect, type Page } from '@playwright/test';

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
    await this.page.getByLabel('Kata sandi').fill(registration.password);
    await this.page.getByLabel('Nomor WhatsApp').fill(registration.whatsApp);
    await this.page.getByLabel('Saya berusia 18 tahun ke atas.').check();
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
    await this.page.getByLabel('Kata sandi').fill(password);
    await this.page.getByRole('button', { name: 'Masuk', exact: true }).click();
  }

  async loginWithPasskey(): Promise<void> {
    await this.page.getByRole('button', { name: 'Masuk dengan passkey' }).click();
  }
}

export class AccountScreen {
  constructor(private readonly page: Page) {}

  async logout(): Promise<void> {
    await this.page.goto('/app/pengaturan');
    await this.page.getByRole('button', { name: 'Keluar', exact: true }).click();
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
    await this.page.goto('/app/pengaturan/keamanan');
  }

  async addPasskey(name: string): Promise<void> {
    await this.page.getByLabel('Nama passkey baru').fill(name);
    await this.page.getByRole('button', { name: 'Tambah passkey' }).click();
  }

  async confirmIdentityWithPassword(password: string): Promise<void> {
    const dialog = this.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    await dialog.getByLabel('Kata sandi').fill(password);
    await dialog.getByRole('button', { name: 'Konfirmasi', exact: true }).click();
  }

  async confirmIdentityWithPasskey(): Promise<void> {
    const dialog = this.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    await dialog.getByRole('button', { name: 'Konfirmasi dengan passkey' }).click();
  }

  async deletePasskey(name: string): Promise<void> {
    await this.page.getByRole('button', { name: `Hapus ${name}` }).click();
  }

  async logoutEverywhere(): Promise<void> {
    await this.page.getByRole('button', { name: 'Keluar dari semua perangkat' }).click();
  }
}
