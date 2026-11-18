import type { Page } from '@playwright/test';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { gotoReady } from '../../screens/hydration';

async function expectHome(page: Page): Promise<void> {
  await gotoReady(page, '/app');
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Ringkasan 30 hari' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Kotak Tugas' })).toBeVisible();
  await expectNoSevereA11yViolations(page);
}

test(
  'E2E-26 axe pada beranda empat peran dan grafik terbaca sebagai tabel',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'NFR-12, FR-DSH-01, 19.2, BR-RPT-03' },
  },
  async ({ asStore, asConsignor, asJastiper, asBuyer, factory }) => {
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
    await factory.stock(partnershipID, roti, 10);
    await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: 10,
      remaining: 6,
    });

    await expectHome(store.page);
    await expect(
      store.page.getByRole('definition').filter({ hasText: /^Rp8\.000$/ }),
    ).toBeVisible();
    const chart = store.page.getByRole('region', { name: 'Omzet harian' });
    await chart.getByRole('button', { name: 'Lihat sebagai tabel' }).click();
    await expect(chart.getByRole('table', { name: 'Omzet harian' })).toBeVisible();
    await expect(chart.getByRole('button', { name: 'Lihat sebagai grafik' })).toBeVisible();
    await expectNoSevereA11yViolations(store.page);
    const quickCount = store.page.getByRole('region', { name: 'Hitung cepat' });
    await expect(quickCount.getByRole('link', { name: /^Hitung Sisa / })).toBeVisible();

    await expectHome(consignor.page);
    await expect(
      consignor.page.getByRole('definition').filter({ hasText: /^Rp7\.000$/ }),
    ).toHaveCount(2);

    const jastiper = await asJastiper({ ownerName: 'Laras Putri', name: 'Jastip Laras' });
    await expectHome(jastiper.page);

    const buyer = await asBuyer();
    await expectHome(buyer.page);
  },
);
