import type { Page } from '@playwright/test';
import { hoursLater, wibLocal } from '../fixtures/dates';
import { confirmIdentity } from './ajuan';
import { gotoReady } from './hydration';
import { openFromMenu } from './menu';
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
  daysAhead?: number;
}

export interface OrderEntry {
  name: string;
  qty: string;
  cap?: string;
}

const DAY_HOURS = 24;
const ORDER_PREFIX = 'Pesanan ';

export function codeOf(path: string): string {
  return path.split('/').pop() ?? '';
}

export async function orderNumberOf(page: Page): Promise<string> {
  const heading = await page.getByRole('heading', { level: 1 }).textContent();
  return (heading ?? '').replace(ORDER_PREFIX, '').trim();
}

export async function ensureInApp(page: Page): Promise<void> {
  if (!new URL(page.url(), 'http://x').pathname.startsWith('/app')) await gotoReady(page, '/app');
}

export class JastiperScreen {
  constructor(private readonly page: Page) {}

  async openSession(plan: SessionPlan, password: string): Promise<string> {
    await ensureInApp(this.page);
    await openFromMenu(this.page, 'Buka sesi');
    await this.fillSchedule(plan);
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
    for (const item of plan.items) await this.addItem(item);
    return this.signAndOpen(password);
  }

  private async fillSchedule(plan: SessionPlan): Promise<void> {
    const at = (hours: number) =>
      wibLocal(hoursLater(plan.now, (plan.daysAhead ?? 0) * DAY_HOURS + hours));
    await this.page.getByLabel('Judul sesi').fill(plan.title);
    await this.page.getByLabel('Batas pesan').fill(at(2));
    await this.page.getByLabel('Mulai belanja').fill(at(3));
    await this.page.getByLabel('Selesai belanja').fill(at(DAY_HOURS + 3));
    await this.page.getByLabel('Perkiraan tiba dari').fill(at(3 * DAY_HOURS).slice(0, 10));
    await this.page.getByLabel('Perkiraan tiba sampai').fill(at(5 * DAY_HOURS).slice(0, 10));
  }

  private async addItem(item: CatalogEntry): Promise<void> {
    await this.page.getByLabel('Nama barang').fill(item.name);
    await this.page.getByLabel('Perkiraan harga').fill(item.estimate);
    await this.page.getByRole('button', { name: 'Tambah barang' }).click();
    await this.page.getByText(`${item.name} masuk katalog.`).waitFor();
  }

  private async signAndOpen(password: string): Promise<string> {
    await this.page.getByRole('button', { name: 'Tandatangani Syarat Sesi dan buka' }).click();
    const dialog = this.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    const opened = this.page.getByText('Syarat Sesi ditandatangani. Sesi menerima pesanan.');
    await dialog.or(opened).first().waitFor();
    if (await dialog.isVisible()) await confirmIdentity(this.page, password);
    await opened.waitFor();
    const link = await this.page.getByRole('link', { name: /^\/jastip\// }).textContent();
    return (link ?? '').trim();
  }

  async confirmPaymentFromMoney(number: string): Promise<void> {
    await openFromMenu(this.page, 'Uang');
    const accept = this.page.getByRole('button', { name: `Uang diterima ${number}` });
    await accept.click();
    await accept.waitFor({ state: 'detached' });
  }

  async openOrder(number: string): Promise<void> {
    await openFromMenu(this.page, 'Pesanan');
    await this.page.getByRole('link', { name: number, exact: true }).click();
    await this.page.getByRole('heading', { name: `Pesanan ${number}` }).waitFor();
  }

  async openShopping(title: string): Promise<void> {
    await openFromMenu(this.page, 'Sesi');
    await this.page.getByRole('link', { name: `Belanja ${title}` }).click();
    await this.page.getByRole('heading', { name: `Belanja ${title}` }).waitFor();
  }

  async recordBought(subject: string, qty: string, total: string): Promise<void> {
    await this.page.getByLabel(`Jumlah terbeli ${subject}`).fill(qty);
    await this.page.getByLabel(`Total struk ${subject}`).fill(total);
    await takePhoto(this.page, `Foto struk ${subject}`);
    const save = this.page.getByRole('button', { name: `Simpan terbeli ${subject}` });
    await save.click();
    await save.waitFor({ state: 'detached' });
  }

  async recordUnavailable(subject: string): Promise<void> {
    await this.page.getByRole('button', { name: `${subject} tidak tersedia` }).click();
  }

  async issueBill(shipping: string): Promise<void> {
    await this.page.getByLabel('Ongkir nyata').fill(shipping);
    await this.page.getByRole('button', { name: 'Terbitkan Tagihan Akhir' }).click();
  }
}

export class BuyerScreen {
  constructor(private readonly page: Page) {}

  async findSession(code: string): Promise<void> {
    await ensureInApp(this.page);
    await openFromMenu(this.page, 'Cari jastip');
    await this.page
      .getByRole('listitem')
      .filter({ hasText: `Kode ${code}` })
      .getByRole('button')
      .click();
    await this.page.getByRole('dialog').getByRole('link', { name: 'Pesan lewat sesi ini' }).click();
    await this.page.getByRole('button', { name: 'Hitung perkiraan' }).waitFor();
  }

  async fillOrder(path: string, lines: OrderEntry[]): Promise<void> {
    await gotoReady(this.page, path);
    await this.fillLines(lines);
  }

  async fillLines(lines: OrderEntry[]): Promise<void> {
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

  async review(stars: number, text: string): Promise<void> {
    await this.page.getByRole('radio', { name: `${stars} bintang` }).check();
    await this.page.getByRole('textbox', { name: 'Ulasan' }).fill(text);
    await this.page.getByRole('button', { name: 'Kirim ulasan' }).click();
  }
}
