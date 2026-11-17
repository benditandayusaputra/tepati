import type { Page } from '@playwright/test';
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

  async activate(): Promise<void> {
    await gotoReady(this.page, '/app/buku');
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

  async recordCapital(amount: string): Promise<void> {
    await gotoReady(this.page, '/app/buku/catat');
    await this.page.getByLabel('Jenis').selectOption({ label: 'Setor modal' });
    await this.page.getByLabel('Jumlah').fill(amount);
    await this.page.getByLabel('Keterangan').fill('Setor modal awal');
    await this.page.getByRole('button', { name: 'Simpan transaksi' }).click();
  }
}
