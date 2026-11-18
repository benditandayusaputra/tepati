import type { Page } from '@playwright/test';

export class ListScreen {
  constructor(private readonly page: Page) {}

  async filterBy(label: string, option: string): Promise<void> {
    const field = this.page.getByLabel(label, { exact: true });
    if (!(await field.isVisible())) await this.page.getByText('Saringan lain').click();
    await field.selectOption({ label: option });
    await this.page.getByRole('button', { name: 'Terapkan saringan' }).click();
  }

  async nextPage(): Promise<void> {
    await this.page.getByRole('link', { name: 'Halaman berikutnya' }).click();
  }

  async firstPage(): Promise<void> {
    await this.page.getByRole('link', { name: 'Halaman pertama' }).click();
  }

  async showAll(): Promise<void> {
    await this.page.getByRole('link', { name: 'Tampilkan semua' }).click();
  }
}
