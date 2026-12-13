import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';

const PAPUA_CITY = '91.71';

test(
  'E2E-08 toko mengumumkan tutup, rencana antar batal dan penitip menerima spanduk mendesak',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-JDW-01, FR-JDW-03, FR-JDW-06, BR-JDW-03, BR-JDW-06, BR-JDW-10, FR-NTF-10',
    },
  },
  async ({ asStore, asConsignor, factory }) => {
    const store = await asStore({ name: 'Kios Mama Yosina', cityCode: PAPUA_CITY });
    const consignor = await asConsignor({ name: 'Sagu Lani', cityCode: PAPUA_CITY });
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    const page = store.page;

    await page.goto('/app/jadwal');
    await expect(page.getByText('Semua jam dalam zona WIT.')).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await page.getByRole('group', { name: 'Senin' }).getByText('Jam tertentu').click();
    await expect(
      page.getByRole('group', { name: 'Senin' }).getByRole('radio', { name: 'Jam tertentu' }),
    ).toBeChecked();
    await page.getByLabel('Jam buka Senin').fill('08:00');
    await page.getByLabel('Jam tutup Senin').fill('17:00');
    await page.getByRole('button', { name: 'Simpan jam buka' }).click();
    await expect(page.getByText('Jam buka disimpan.')).toBeVisible();

    await consignor.page.goto(`/app/antar/rencana?mitra=${partnershipID}`);
    await expectNoSevereA11yViolations(consignor.page);
    await consignor.page.getByLabel('Tanggal antar').fill('2030-01-07');
    await consignor.page.getByLabel('Mulai').fill('08:00');
    await consignor.page.getByLabel('Selesai').fill('09:00');
    await consignor.page.getByRole('button', { name: 'Ajukan rencana antar' }).click();
    await expect(consignor.page.getByText(/, Menunggu jawaban toko$/)).toBeVisible();

    await page.goto(consignor.page.url());
    await page.getByRole('button', { name: 'Siap terima' }).click();
    await expect(page.getByText('Rencana dikonfirmasi.')).toBeVisible();

    await page.goto('/app/jadwal/tutup');
    await expectNoSevereA11yViolations(page);
    await page.getByLabel('Jenis tutup').selectOption('PLANNED');
    await page.getByLabel('Mulai tutup').fill('2030-01-07T00:00');
    await page.getByLabel('Buka kembali').fill('2030-01-08T00:00');
    await page.getByRole('button', { name: 'Umumkan' }).click();

    await expect(page.getByRole('status')).toHaveText(/Pengumuman PT-\d{6}-0001 tersimpan/);
    await expect(page.getByText('Sagu Lani: Tepat waktu')).toBeVisible();

    const banner = consignor.page.getByRole('alert');
    await expect(banner).toContainText('Kios Mama Yosina mengumumkan tutup', { timeout: 3000 });
    const bannerBox = await banner.boundingBox();
    const titleBox = await consignor.page.getByRole('heading', { level: 1 }).first().boundingBox();
    expect(titleBox?.y ?? 0).toBeGreaterThanOrEqual((bannerBox?.y ?? 0) + (bannerBox?.height ?? 0));
    await consignor.page.reload();
    await expect(consignor.page.getByText(/, Batal karena toko tutup$/)).toBeVisible();

    await consignor.page.goto(`/app/jadwal/toko/${store.organization.id}`);
    await expect(
      consignor.page.getByRole('heading', { name: 'Kalender Kios Mama Yosina' }),
    ).toBeVisible();
    await expect(consignor.page.getByText('14 hari ke depan, jam dalam zona WIT.')).toBeVisible();
  },
);
