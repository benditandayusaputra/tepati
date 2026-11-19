import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { RegisterBusinessScreen } from '../../screens/usaha';

test(
  'E2E-26 daftarkan usaha, navigasi berganti peran, halaman usaha lulus axe',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'FR-ORG-01, FR-ORG-04, FR-ORG-08, FR-ORG-10, NFR-12' },
  },
  async ({ asBuyer }) => {
    const { page } = await asBuyer();
    const registration = new RegisterBusinessScreen(page);
    await registration.open();
    await expectNoSevereA11yViolations(page);
    await registration.register({
      typeLabel: 'Penitip',
      name: 'Kue Bu Rina',
      provinceName: 'Jawa Tengah',
      cityName: 'Kota Semarang',
    });

    await expect(page.getByRole('heading', { name: 'Kue Bu Rina', level: 1 })).toBeVisible();
    await expect(page.getByText('Penitip, Kota Semarang, zona waktu WIB')).toBeVisible();
    await expect(
      page.getByRole('navigation', { name: 'Navigasi utama' }).getByRole('link', { name: 'Antar' }),
    ).toBeVisible();
    await expectNoSevereA11yViolations(page);

    await page.getByRole('link', { name: 'Atur cara bayar' }).click();
    await expect(page.getByRole('heading', { name: 'Cara bayar', level: 1 })).toBeVisible();
    await expectNoSevereA11yViolations(page);

    await page.goto('/app/dokumen');
    await expect(page.getByText('Belum ada dokumen.')).toBeVisible();
    await expectNoSevereA11yViolations(page);

    await page.goto('/cek');
    await expect(page.getByRole('heading', { name: 'Cek Dokumen' })).toBeVisible();
    await page.getByText('Rincian teknis untuk pemeriksa').click();
    await expect(page.getByText(/\(Ed25519\)/)).toBeVisible();
    await expectNoSevereA11yViolations(page);
  },
);
