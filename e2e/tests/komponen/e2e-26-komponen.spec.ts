import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';

test(
  'E2E-26 halaman komponen lulus axe dan kontras',
  {
    tag: ['@p0', '@chromium', '@chromium-mobile'],
    annotation: { type: 'req', description: 'NFR-12, 29.2, 29.5' },
  },
  async ({ page }) => {
    await page.goto('/__komponen');
    await expect(page.getByRole('heading', { name: 'Komponen sistem desain' })).toBeVisible();
    await expectNoSevereA11yViolations(page);

    const counter = page.getByRole('group', { name: 'sisa Roti Manis' });
    await counter.getByRole('button', { name: 'Tambah sisa Roti Manis' }).click();
    await expect(counter.getByText('3', { exact: true })).toBeVisible();
    await expect(page.getByRole('img', { name: 'Status: sesuai' })).toBeVisible();
  },
);
