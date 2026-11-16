import { expect, test } from '../../fixtures/actors';

test(
  'E2E-28 asap: beranda, API sehat, dan halaman masuk terbuka tanpa mengubah data',
  { tag: ['@smoke', '@chromium'], annotation: { type: 'req', description: 'NFR-19' } },
  async ({ page }) => {
    await page.goto('/');
    await expect(page.getByRole('heading', { level: 1 })).toHaveText(
      'Titip apa pun, janjinya ditepati.',
    );

    const health = await page.request.get('/api/health');
    expect(health.status()).toBe(200);
    expect(await health.json()).toMatchObject({ code: 'OK', data: { status: 'ok' } });

    await page.getByRole('link', { name: 'Masuk', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'Masuk ke Tepati' })).toBeVisible();
  },
);
