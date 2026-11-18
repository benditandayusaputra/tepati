import type { Page } from '@playwright/test';
import { SecurityScreen } from './akun';
import { gotoReady } from './hydration';

export interface MaterialPurchase {
  name: string;
  unit: string;
  content: string;
  price: string;
}

export interface RecipeLine {
  material: string;
  qty: string;
}

export class BookScreen {
  constructor(private readonly page: Page) {}

  async activate(taxpayerForm?: string): Promise<void> {
    await gotoReady(this.page, '/app/buku');
    if (taxpayerForm) {
      await this.page.getByLabel('Bentuk wajib pajak').selectOption({ label: taxpayerForm });
    }
    await this.page.getByRole('button', { name: 'Aktifkan pembukuan' }).click();
    await this.page.getByRole('navigation', { name: 'Menu buku' }).waitFor();
  }

  async buyMaterial(purchase: MaterialPurchase): Promise<void> {
    await gotoReady(this.page, '/app/buku/bahan');
    await this.page.getByLabel('Nama bahan').fill(purchase.name);
    await this.page.getByLabel('Satuan dasar').selectOption({ label: purchase.unit });
    await this.page.getByRole('button', { name: 'Tambah bahan' }).click();
    await this.page.getByText(`${purchase.name} ditambahkan.`).waitFor();
    await this.page.getByLabel('Bahan dibeli').selectOption({ label: purchase.name });
    await this.page.getByLabel('Isi per kemasan').fill(purchase.content);
    await this.page.getByLabel('Harga total').fill(purchase.price);
    await this.page.getByRole('button', { name: 'Simpan pembelian' }).click();
    await this.page.getByText('Pembelian bahan dicatat.').waitFor();
  }

  async saveRecipe(
    product: string,
    recipe: { yield: string; conversion: string; lines: RecipeLine[] },
  ): Promise<void> {
    await gotoReady(this.page, '/app/buku/produksi');
    await this.page.getByRole('link', { name: product }).click();
    await this.page.getByLabel('Hasil per adonan').fill(recipe.yield);
    await this.page.getByLabel('Biaya konversi standar per adonan').fill(recipe.conversion);
    for (const [index, line] of recipe.lines.entries()) {
      await this.page
        .getByLabel(`Bahan ${index + 1}`, { exact: true })
        .selectOption({ label: line.material });
      await this.page.getByLabel(`Jumlah bahan ${index + 1}`).fill(line.qty);
    }
    await this.page.getByRole('button', { name: 'Simpan resep' }).click();
  }

  async produce(batches: string, actualYield: string, conversion: string): Promise<void> {
    await this.page.getByLabel('Jumlah adonan').fill(batches);
    await this.page.getByLabel('Hasil nyata').fill(actualYield);
    await this.page.getByLabel('Biaya konversi nyata').fill(conversion);
    await this.page.getByRole('button', { name: 'Simpan produksi' }).click();
  }

  async recordCapital(
    amount: string,
    description = 'Setor modal awal',
    cashAccount?: string,
  ): Promise<void> {
    await gotoReady(this.page, '/app/buku/catat');
    await this.page.getByLabel('Jenis').selectOption({ label: 'Setor modal' });
    await this.page.getByLabel('Jumlah').fill(amount);
    await this.page.getByLabel('Keterangan').fill(description);
    if (cashAccount) {
      await this.page.getByLabel('Kas atau bank').selectOption({ label: cashAccount });
    }
    await this.page.getByRole('button', { name: 'Simpan transaksi' }).click();
    await this.page.getByRole('heading', { name: /^Jurnal JU-/ }).waitFor();
  }

  async addSubaccount(parentLabel: string, name: string): Promise<void> {
    await gotoReady(this.page, '/app/buku/akun');
    await this.page.getByRole('button', { name: 'Tambah subakun' }).click();
    const dialog = this.page.getByRole('dialog', { name: 'Tambah subakun' });
    await dialog.getByLabel('Akun induk').selectOption({ label: parentLabel });
    await dialog.getByLabel('Nama subakun').fill(name);
    await dialog.getByRole('button', { name: 'Simpan subakun' }).click();
  }

  async closeMonth(): Promise<void> {
    await this.page.getByRole('button', { name: /^Tutup buku / }).click();
  }

  async reopenMonth(reason: string, password: string): Promise<void> {
    await this.page.getByRole('button', { name: /^Buka kembali (?!periode)/ }).click();
    const dialog = this.page.getByRole('dialog', { name: /^Buka kembali / });
    await dialog.getByLabel('Alasan membuka kembali').fill(reason);
    await dialog.getByRole('button', { name: 'Buka kembali periode' }).click();
    await new SecurityScreen(this.page).confirmIdentityWithPassword(password);
  }

  async recordTaxPayment(ntpn: string): Promise<void> {
    await this.page
      .getByRole('button', { name: /^Catat setor/ })
      .first()
      .click();
    const dialog = this.page.getByRole('dialog', { name: /^Catat setor PPh final/ });
    await dialog.getByLabel('NTPN').fill(ntpn);
    await dialog.getByRole('button', { name: 'Simpan setor' }).click();
  }
}
