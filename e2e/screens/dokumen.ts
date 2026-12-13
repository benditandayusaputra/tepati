import type { Download, Page } from '@playwright/test';

export class DocumentScreen {
  constructor(private readonly page: Page) {}

  async open(documentID: string): Promise<void> {
    await this.page.goto(`/app/dokumen/${documentID}`);
  }

  async signWithPassword(password: string): Promise<void> {
    await this.page.getByRole('checkbox', { name: /Saya menerima penawaran ini/ }).check();
    await this.page.getByRole('button', { name: 'Tandatangani' }).click();
    const dialog = this.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    await dialog.getByLabel('Kata sandi', { exact: true }).fill(password);
    await dialog.getByRole('button', { name: 'Konfirmasi', exact: true }).click();
  }

  async downloadOfficialPDF(): Promise<Download> {
    const download = this.page.waitForEvent('download');
    await this.page.getByRole('link', { name: 'Unduh PDF resmi' }).click();
    return download;
  }

  verifyCodeLink() {
    return this.page.getByRole('link', {
      name: /^[A-Z2-7]{4}-[A-Z2-7]{4}-[A-Z2-7]{4}-[A-Z2-7]{4}$/,
    });
  }
}

export class DocumentCheckScreen {
  constructor(private readonly page: Page) {}

  async open(code: string): Promise<void> {
    await this.page.goto(`/cek/${code}`);
  }

  async compare(fileName: string, bytes: Buffer): Promise<void> {
    await this.page
      .getByLabel('Jatuhkan PDF di sini atau pilih berkas')
      .setInputFiles({ name: fileName, mimeType: 'application/pdf', buffer: bytes });
  }
}
