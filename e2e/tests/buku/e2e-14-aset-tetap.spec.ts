import { gotoReady, reloadReady } from '../../screens/hydration';
import { expect, test } from '../../fixtures/actors';
import { wibLocal, wibMonthStart } from '../../fixtures/dates';
import { BookScreen } from '../../screens/buku';

const RUN_MINUTE = 31;
const HALF_MONTH_DAYS = 15;
const DAY_MS = 24 * 60 * 60 * 1000;

test(
  'E2E-14 aset tetap oven, jam dimajukan ke tanggal 1 dua bulan berikutnya, nilai buku Rp5.750.000',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'AK-7, FR-AKT-11, FR-AKT-12, BR-AKT-27, BR-AKT-29' },
  },
  async ({ asConsignor, serverClock }) => {
    test.slow();
    const acquired = await serverClock.now();
    const firstRun = wibMonthStart(acquired, 1, RUN_MINUTE);
    const secondRun = wibMonthStart(acquired, 2, RUN_MINUTE);
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const page = consignor.page;
    await new BookScreen(page).activate();

    await gotoReady(page, '/app/buku/aset');
    await page.getByLabel('Nama aset').fill('Oven');
    await page.getByLabel('Harga perolehan').fill('6000000');
    await page.getByLabel('Masa manfaat (bulan)').fill('48');
    await page.getByRole('button', { name: 'Lihat jadwal penyusutan' }).click();
    await expect(
      page.getByText('Bulan pertama Rp125.000, jumlah 48 bulan Rp6.000.000.'),
    ).toBeVisible();
    await page.getByRole('button', { name: 'Simpan aset' }).click();
    await expect(page.getByText('Oven dicatat.')).toBeVisible();
    await expect(page.getByText('Nilai buku Rp6.000.000')).toBeVisible();

    await serverClock.set(
      new Date(Math.min(firstRun.getTime(), acquired.getTime() + HALF_MONTH_DAYS * DAY_MS)),
    );
    await reloadReady(page);
    await serverClock.set(firstRun);
    await reloadReady(page);
    await expect(page.getByText('Nilai buku Rp5.875.000')).toBeVisible();
    await serverClock.set(new Date(firstRun.getTime() + HALF_MONTH_DAYS * DAY_MS));
    await reloadReady(page);
    await serverClock.set(secondRun);
    await reloadReady(page);
    await expect(page.getByText('Nilai buku Rp5.750.000')).toBeVisible();
    await page.getByRole('link', { name: 'Jadwal penyusutan Oven' }).click();
    await expect(page.getByRole('heading', { name: 'Jadwal penyusutan' })).toBeVisible();
    await expect
      .poll(async () => {
        await reloadReady(page);
        return page.getByRole('cell', { name: 'Diposting', exact: true }).count();
      })
      .toBe(2);
    await expect(page.getByRole('cell', { name: 'Belum diposting' })).toHaveCount(1);

    const from = wibLocal(wibMonthStart(acquired, 0, 0)).slice(0, 10);
    const to = wibLocal(new Date(secondRun.getTime() - DAY_MS)).slice(0, 10);
    await gotoReady(page, `/app/buku/laporan?dari=${from}&sampai=${to}`);
    const income = page.getByRole('region', { name: 'Laporan Laba Rugi' });
    await expect(income.getByText('Beban penyusutan')).toBeVisible();
    await expect(income.getByText('Rp250.000').first()).toBeVisible();
  },
);
