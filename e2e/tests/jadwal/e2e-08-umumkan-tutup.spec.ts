import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';

const PAPUA_CITY = '91.71';

test(
  'E2E-08 toko mengumumkan tutup dan ketepatan tersimpan per mitra',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-JDW-01, FR-JDW-03, FR-JDW-06, BR-JDW-03, BR-JDW-10',
    },
  },
  async ({ asStore, asConsignor, factory }) => {
    const store = await asStore({ name: 'Kios Mama Yosina', cityCode: PAPUA_CITY });
    const consignor = await asConsignor({ name: 'Sagu Lani', cityCode: PAPUA_CITY });
    await factory.partnership(store.organization.id, consignor.organization.id);
    const page = store.page;

    await page.goto('/app/jadwal');
    await expect(page.getByText('Semua jam dalam zona WIT.')).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await page.getByRole('checkbox', { name: 'Senin' }).check();
    await page.getByLabel('Jam buka Senin').fill('08:00');
    await page.getByLabel('Jam tutup Senin').fill('17:00');
    await page.getByRole('button', { name: 'Simpan jam buka' }).click();
    await expect(page.getByRole('status')).toHaveText('Jam buka disimpan.');

    await page.getByRole('link', { name: 'Umumkan tutup' }).click();
    await expectNoSevereA11yViolations(page);
    await page.getByLabel('Jenis tutup').selectOption('PLANNED');
    await page.getByLabel('Mulai tutup').fill('2030-01-07T00:00');
    await page.getByLabel('Buka kembali').fill('2030-01-08T00:00');
    await page.getByRole('button', { name: 'Umumkan' }).click();

    await expect(page.getByRole('status')).toHaveText(/Pengumuman PT-\d{6}-0001 tersimpan/);
    await expect(page.getByText('Sagu Lani: Tepat waktu')).toBeVisible();

    await consignor.page.goto(`/app/jadwal/toko/${store.organization.id}`);
    await expect(
      consignor.page.getByRole('heading', { name: 'Kalender Kios Mama Yosina' }),
    ).toBeVisible();
    await expect(consignor.page.getByText('14 hari ke depan, jam dalam zona WIT.')).toBeVisible();
  },
);
