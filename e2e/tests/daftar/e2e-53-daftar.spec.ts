import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { ListScreen } from '../../screens/daftar';
import { gotoReady } from '../../screens/hydration';

const LIST_PAGE_SIZE = 25;
const DROPS_MADE = LIST_PAGE_SIZE + 1;
const REMAINING = 20;

test(
  'E2E-53 daftar Titipan, Hitung Sisa, dan Setoran bisa disaring dan dibuka per halaman, kartu stok menaut ke sumbernya',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-DRP-10, FR-CNT-11, FR-STL-13, FR-STK-04, 26.8, 29.9, NFR-12',
    },
  },
  async ({ asStore, asConsignor, factory }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    const roti = await factory.product(consignor.organization.id, {
      name: 'Roti Manis',
      sku: 'ROT-0001',
    });
    await factory.terms(partnershipID, [
      { productID: roti, model: 'FIXED_DEPOSIT', retailPrice: 2000, depositPrice: 1750 },
    ]);
    for (let made = 0; made < DROPS_MADE; made++) await factory.stock(partnershipID, roti, 1);
    const countID = await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: DROPS_MADE,
      remaining: REMAINING,
    });

    const list = new ListScreen(store.page);
    await gotoReady(store.page, '/app/titipan');
    const drops = store.page
      .getByRole('table', { name: 'Daftar Titipan' })
      .getByRole('link', { name: /^TM-/ });
    await expect(drops).toHaveCount(LIST_PAGE_SIZE);
    await expectNoSevereA11yViolations(store.page);
    await list.nextPage();
    await expect(drops).toHaveCount(1);
    await list.previousPage();
    await expect(drops).toHaveCount(LIST_PAGE_SIZE);

    await list.filterBy('Status', 'Disanggah');
    await expect(store.page.getByText('Tidak ada yang cocok dengan filter ini.')).toBeVisible();
    await list.showAll();
    await expect(drops).toHaveCount(LIST_PAGE_SIZE);

    await gotoReady(store.page, '/app/hitung');
    await store.page
      .getByRole('table', { name: 'Daftar Hitung Sisa' })
      .getByRole('link', { name: /^HS-/ })
      .click();
    await expect(store.page).toHaveURL(new RegExp(`/app/hitung/${countID}$`));

    await gotoReady(consignor.page, '/app/setoran?status=ISSUED');
    await expect(
      consignor.page
        .getByRole('table', { name: 'Daftar Setoran' })
        .getByRole('link', { name: /^ST-/ }),
    ).toHaveCount(1);
    await expectNoSevereA11yViolations(consignor.page);

    await gotoReady(consignor.page, '/app/stok');
    await consignor.page
      .getByRole('table', { name: 'Stok per mitra' })
      .getByRole('link', { name: 'Roti Manis' })
      .click();
    await expect(
      consignor.page.getByRole('heading', { level: 1, name: 'Kartu stok Roti Manis' }),
    ).toBeVisible();
    await expect(consignor.page.getByText(new RegExp(`Sisa sekarang ${REMAINING} `))).toBeVisible();
    const history = consignor.page.getByRole('table', { name: 'Riwayat mutasi' });
    const sold = history.getByRole('row', { name: /Terjual/ });
    await expect(sold).toHaveCount(1);
    await expect(
      sold.getByRole('cell', { name: `-${DROPS_MADE - REMAINING}`, exact: true }),
    ).toBeVisible();
    await expectNoSevereA11yViolations(consignor.page);
    await sold.getByRole('link', { name: /^HS-/ }).click();
    await expect(consignor.page).toHaveURL(new RegExp(`/app/hitung/${countID}$`));
  },
);
