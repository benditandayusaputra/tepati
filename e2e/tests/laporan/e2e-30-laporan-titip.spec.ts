import {
  expect,
  expectNoSevereA11yViolations,
  test,
  type BusinessActor,
} from '../../fixtures/actors';
import type { Factory } from '../../fixtures/server';
import { gotoReady } from '../../screens/hydration';
import { ReportScreen } from '../../screens/laporan';

const FORMULA_NAME = '=HYPERLINK("https://contoh.invalid","Roti")';

async function sellFourOfTen(factory: Factory, store: BusinessActor, consignor: BusinessActor) {
  await factory.openAllDay(store.organization.id);
  const partnershipID = await factory.partnership(store.organization.id, consignor.organization.id);
  const roti = await factory.product(consignor.organization.id, {
    name: FORMULA_NAME,
    sku: 'ROT-0001',
  });
  await factory.terms(partnershipID, [
    { productID: roti, model: 'FIXED_DEPOSIT', retailPrice: 2000, depositPrice: 1750 },
  ]);
  await factory.stock(partnershipID, roti, 10);
  await factory.count({
    partnershipID,
    productID: roti,
    side: 'STORE',
    expected: 10,
    remaining: 6,
    returned: 1,
  });
}

function visibleText(page: BusinessActor['page'], text: string) {
  return page.getByText(text, { exact: true }).filter({ visible: true });
}

test(
  'E2E-30 laporan titip jual: angka cocok dengan dasbor, rentang cepat, Excel aman rumus, dan cetak',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description:
        'FR-RPT-01, FR-RPT-02, FR-RPT-03, FR-RPT-04, FR-RPT-06, FR-RPT-10, FR-RPT-11, FR-RPT-12, FR-RPT-13, FR-RPT-14, BR-RPT-03, BR-RPT-04, BR-RPT-05, EC-68',
    },
  },
  async ({ asStore, asConsignor, factory }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    await sellFourOfTen(factory, store, consignor);
    const page = store.page;
    const screen = new ReportScreen(page);

    await gotoReady(page, '/app');
    await expect(
      page
        .getByRole('definition')
        .filter({ hasText: /^Rp8\.000$/ })
        .first(),
    ).toBeVisible();
    await page
      .getByRole('navigation', { name: 'Navigasi utama' })
      .getByRole('link', { name: 'Laporan', exact: true })
      .click();
    await expect(page).toHaveURL(/\/app\/laporan$/);
    await expect(page.getByRole('heading', { level: 1, name: 'Laporan' })).toBeVisible();
    await expect(page.getByRole('tab', { name: 'Penjualan' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    const sales = screen.region('Laporan penjualan');
    for (const value of [/^Rp8\.000$/, /^Rp7\.000$/, /^10%$/]) {
      await expect(sales.getByRole('definition').filter({ hasText: value })).toBeVisible();
    }
    await expectNoSevereA11yViolations(page);

    await screen.chooseRange('Bulan lalu');
    await expect(page).toHaveURL(/rentang=bulan-lalu/);
    await expect(visibleText(page, 'Belum ada penjualan pada rentang ini.')).toBeVisible();
    await screen.chooseRange('30 hari');
    await expect(sales.getByRole('definition').filter({ hasText: /^Rp8\.000$/ })).toBeVisible();

    await screen.groupBy('Produk');
    const sheet = await screen.downloadExcel();
    expect(sheet.fileName).toMatch(/^laporan-penjualan-\d{4}-\d{2}-\d{2}-\d{4}-\d{2}-\d{2}\.xlsx$/);
    const worksheet = sheet.parts.get('xl/worksheets/sheet1.xml') ?? '';
    expect(worksheet).toContain('<v>8000</v>');
    expect(worksheet).toContain("'=HYPERLINK(");
    expect(worksheet).not.toContain('<f>');
    expect(await screen.malformedParts(sheet)).toEqual([]);

    await page.emulateMedia({ media: 'print' });
    await expect(page.getByRole('table', { name: 'Penjualan per produk' })).toBeVisible();
    await expect(page.getByRole('navigation', { name: 'Rentang laporan' })).toBeHidden();
    await page.emulateMedia({ media: 'screen' });

    await screen.selectTab('Rekap harian');
    const daily = screen.region('Rekap harian');
    await expect(daily.getByRole('definition').filter({ hasText: /^Rp7\.000$/ })).toBeVisible();
    await expect(
      page
        .getByRole('table', { name: 'Rekap per penitip' })
        .getByRole('cell', { name: 'Roti Mas Anton' }),
    ).toBeVisible();
    await expectNoSevereA11yViolations(page);

    await screen.selectTab('Setoran');
    const byStatus = page.getByRole('table', { name: 'Setoran per status' });
    await expect(byStatus.getByRole('row').filter({ hasText: 'Belum dibayar' })).toContainText(
      'Rp7.000',
    );
    const aging = page.getByRole('table', { name: 'Umur Setoran belum lunas' });
    await expect(aging.getByRole('row').filter({ hasText: 'Belum jatuh tempo' })).toContainText(
      'Rp7.000',
    );
    await expectNoSevereA11yViolations(page);

    await screen.selectTab('Sanggahan');
    await expect(visibleText(page, 'Belum ada sanggahan pada rentang ini.')).toBeVisible();
    await expectNoSevereA11yViolations(page);

    await screen.selectTab('Pembukuan');
    await expect(page.getByRole('link', { name: 'Aktifkan pembukuan' })).toBeVisible();
    await expectNoSevereA11yViolations(page);

    const consignorScreen = new ReportScreen(consignor.page);
    await consignorScreen.open();
    const consignorSales = consignorScreen.region('Laporan penjualan');
    await expect(
      consignorSales.getByRole('definition').filter({ hasText: /^Rp7\.000$/ }),
    ).toBeVisible();
    await expect(consignor.page.getByRole('tab', { name: 'Rekap harian' })).toHaveCount(0);
    await expectNoSevereA11yViolations(consignor.page);

    await consignorScreen.open('?rentang=atur&dari=2024-01-01&sampai=2026-01-02');
    await expect(consignor.page.getByLabel('Sampai')).toHaveAttribute('aria-invalid', 'true');
    await expect(consignor.page.getByLabel('Dari')).toBeVisible();
    await expect(visibleText(consignor.page, 'Rentang paling panjang 366 hari.')).toHaveCount(2);
  },
);
