import type { Page } from '@playwright/test';
import { hoursLater, wibLocal } from '../fixtures/dates';
import { confirmIdentity } from './ajuan';
import { gotoReady } from './hydration';
import { takePhoto } from './titipan';

export interface CatalogEntry {
  name: string;
  estimate: string;
}

export interface SessionPlan {
  title: string;
  now: Date;
  scheme: 'DEPOSIT' | 'FULL_UPFRONT' | 'PAY_ON_HANDOVER';
  quota: string;
  items: CatalogEntry[];
  isMeetup?: boolean;
  feePercent?: string;
}

export interface OrderEntry {
  name: string;
  qty: string;
  cap?: string;
}

const DAY_HOURS = 24;

export class JastiperScreen {
  constructor(private readonly page: Page) {}

  async openSession(plan: SessionPlan, password: string): Promise<string> {
    await gotoReady(this.page, '/app/jastip/sesi/baru');
    await this.page.getByLabel('Judul sesi').fill(plan.title);
    await this.page.getByLabel('Batas pesan').fill(wibLocal(hoursLater(plan.now, 2)));
    await this.page.getByLabel('Mulai belanja').fill(wibLocal(hoursLater(plan.now, 3)));
    await this.page
      .getByLabel('Selesai belanja')
      .fill(wibLocal(hoursLater(plan.now, DAY_HOURS + 3)));
    await this.page
      .getByLabel('Perkiraan tiba dari')
      .fill(wibLocal(hoursLater(plan.now, 3 * DAY_HOURS)).slice(0, 10));
    await this.page
      .getByLabel('Perkiraan tiba sampai')
      .fill(wibLocal(hoursLater(plan.now, 5 * DAY_HOURS)).slice(0, 10));
    await this.page.getByLabel('Kuota pesanan').fill(plan.quota);
    if (plan.isMeetup) {
      await this.page.getByLabel('Serah terima').selectOption('MEETUP');
    } else {
      await this.page.getByLabel('Perkiraan ongkir').fill('45000');
      await this.page.getByLabel('Batas ongkir').fill('55000');
    }
    if (plan.feePercent) await this.page.getByLabel('Upah jasa (%)').fill(plan.feePercent);
    await this.page.getByLabel('Skema bayar').selectOption(plan.scheme);
    await this.page.getByRole('button', { name: 'Simpan draf sesi' }).click();
    for (const item of plan.items) {
      await this.page.getByLabel('Nama barang').fill(item.name);
      await this.page.getByLabel('Perkiraan harga').fill(item.estimate);
      await this.page.getByRole('button', { name: 'Tambah barang' }).click();
      await this.page.getByText(`${item.name} masuk katalog.`).waitFor();
    }
    await this.page.getByRole('button', { name: 'Tandatangani Syarat Sesi dan buka' }).click();
    const dialog = this.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    const opened = this.page.getByText('Syarat Sesi ditandatangani. Sesi menerima pesanan.');
    await dialog.or(opened).first().waitFor();
    if (await dialog.isVisible()) await confirmIdentity(this.page, password);
    await opened.waitFor();
    const link = await this.page.getByRole('link', { name: /^\/jastip\// }).textContent();
    return (link ?? '').trim();
  }

  async recordBought(name: string, qty: string, total: string): Promise<void> {
    await this.page.getByLabel(`Jumlah terbeli ${name}`).fill(qty);
    await this.page.getByLabel(`Total struk ${name}`).fill(total);
    await takePhoto(this.page, `Foto struk ${name}`);
    await this.page.getByRole('button', { name: `Simpan terbeli ${name}` }).click();
  }

  async recordUnavailable(name: string): Promise<void> {
    await this.page.getByRole('button', { name: `${name} tidak tersedia` }).click();
  }

  async issueBill(shipping: string): Promise<void> {
    await this.page.getByLabel('Ongkir nyata').fill(shipping);
    await this.page.getByRole('button', { name: 'Terbitkan Tagihan Akhir' }).click();
  }
}

export class BuyerScreen {
  constructor(private readonly page: Page) {}

  async fillOrder(path: string, lines: OrderEntry[]): Promise<void> {
    await gotoReady(this.page, path);
    for (const line of lines) {
      await this.page.getByLabel(`Jumlah ${line.name}`).fill(line.qty);
      if (line.cap) await this.page.getByLabel(`Batas harga ${line.name}`).fill(line.cap);
    }
    await this.page.getByRole('button', { name: 'Hitung perkiraan' }).click();
  }

  async sign(password: string): Promise<void> {
    await this.page.getByRole('button', { name: 'Tandatangani Perjanjian Pesanan' }).click();
    await confirmIdentity(this.page, password);
  }

  async pay(amount: string): Promise<void> {
    await takePhoto(this.page, 'Foto bukti transfer');
    await this.page.getByRole('button', { name: 'Catat pembayaran' }).click();
    await this.page.getByText(`Pembayaran ${amount}, Menunggu konfirmasi`).waitFor();
  }
}
