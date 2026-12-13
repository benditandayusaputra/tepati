import { gotoReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';

test(
  'E2E-20 Alur H: pembeli memindai QR produk tanpa masuk lalu membuka toko yang menjualnya',
  {
    tag: ['@p0', '@webkit-mobile'],
    annotation: { type: 'req', description: 'FR-PUB-05, FR-PUB-02, BR-PUB-01, BR-PUB-05' },
  },
  async ({ page, asStore, asConsignor, factory }) => {
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const productID = await factory.product(consignor.organization.id, {
      name: 'Roti Manis',
      sku: 'ROT-0001',
    });
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    await factory.terms(partnershipID, [
      { productID, model: 'FIXED_DEPOSIT', retailPrice: 2000, depositPrice: 1750 },
    ]);
    await factory.listing(store.organization.id, { latitude: -6.9667, longitude: 110.4167 });
    await factory.openAllDay(store.organization.id);

    const productPath = `/p/${consignor.organization.slug}/ROT-0001`;
    await gotoReady(page, productPath);
    await expect(page.getByRole('heading', { name: 'Roti Manis', level: 1 })).toBeVisible();
    await expect(page.getByText('Belum ada toko yang menampilkan produk ini.')).toBeVisible();

    await gotoReady(store.page, `/app/mitra/${partnershipID}`);
    const toggle = store.page.getByLabel('Tampilkan toko saya sebagai tempat membeli produk');
    await toggle.check();
    await expect(toggle).toBeChecked();
    await store.page.reload();
    await expect(toggle).toBeChecked();
    await gotoReady(page, productPath);
    await expect(page.getByText('Belum ada toko yang menampilkan produk ini.')).toBeVisible();

    await factory.stock(partnershipID, productID, 10);
    await gotoReady(page, productPath);
    await expect(page.getByRole('link', { name: 'Warung Bu Sri' })).toBeVisible();
    await expect(page.getByRole('main').getByRole('link', { name: 'Masuk' })).toHaveCount(0);
    await expectNoSevereA11yViolations(page);

    await page.getByRole('link', { name: 'Warung Bu Sri' }).click();
    await expect(page.getByRole('heading', { name: 'Warung Bu Sri', level: 1 })).toBeVisible();
    await expect(page.getByRole('status')).toHaveText('Buka');
    await expect(page.getByRole('heading', { name: 'Jam buka' })).toBeVisible();
    await expectNoSevereA11yViolations(page);
  },
);
