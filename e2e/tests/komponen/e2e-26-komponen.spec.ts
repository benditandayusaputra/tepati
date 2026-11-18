import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { gotoReady } from '../../screens/hydration';

test(
  'E2E-26 halaman komponen lulus axe dan kontras',
  {
    tag: ['@p0', '@chromium', '@chromium-mobile'],
    annotation: { type: 'req', description: 'NFR-12, 29.2, 29.5, 29.9' },
  },
  async ({ page }) => {
    await gotoReady(page, '/__komponen');
    await expect(page.getByRole('heading', { name: 'Komponen sistem desain' })).toBeVisible();
    await expectNoSevereA11yViolations(page);

    const counter = page.getByRole('group', { name: 'sisa Roti Manis' });
    await counter.getByRole('button', { name: 'Tambah sisa Roti Manis' }).click();
    await expect(counter.getByText('3', { exact: true })).toBeVisible();
    await expect(page.getByRole('img', { name: 'Status: sesuai' })).toBeVisible();

    for (const name of ['Kartu angka', 'Tabel', 'Grafik']) {
      await expect(page.getByRole('heading', { name, exact: true })).toBeVisible();
    }

    const chart = page.getByRole('region', { name: 'Omzet harian contoh' });
    await chart.getByRole('button', { name: 'Lihat sebagai tabel' }).click();
    await expect(chart.getByRole('button', { name: 'Lihat sebagai grafik' })).toBeVisible();
    await expect(chart.getByRole('table', { name: 'Omzet harian contoh' })).toBeVisible();

    await page.getByRole('button', { name: 'Buka dialog' }).click();
    const dialog = page.getByRole('dialog', { name: 'Tolak hitungan?' });
    await expect(dialog).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();

    await page.getByRole('button', { name: 'Tampilkan toast' }).click();
    await expect(page.getByText('Hitungan disimpan.')).toBeVisible();
    await page.getByRole('button', { name: 'Tutup pemberitahuan' }).focus();
    await page.keyboard.press('Enter');
    await expect(page.getByText('Hitungan disimpan.')).toBeHidden();
    await expect(page.getByRole('button', { name: 'Tampilkan toast' })).toBeFocused();

    await expectNoSevereA11yViolations(page);
  },
);
