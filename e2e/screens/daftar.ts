import { expect, type Page } from '@playwright/test';

export class ListScreen {
  constructor(private readonly page: Page) {}

  async filterBy(label: string, option: string): Promise<void> {
    const field = this.page.getByLabel(label, { exact: true });
    if (!(await field.isVisible())) await this.page.getByText('Filter lain').click();
    await field.selectOption({ label: option });
    await expect(this.page.getByRole('link', { name: 'Hapus filter' })).toBeVisible();
  }

  async nextPage(): Promise<void> {
    await this.page.getByRole('link', { name: 'Halaman berikutnya' }).click();
  }

  async previousPage(): Promise<void> {
    await this.page.getByRole('button', { name: 'Halaman sebelumnya' }).click();
  }

  async showAll(): Promise<void> {
    await this.page.getByRole('link', { name: 'Tampilkan semua' }).click();
  }
}
