import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { ScanScreen, StoreDropScreen } from '../../screens/konfirmasi';

test(
  'E2E-04 Alur C Titipan Masuk dengan Konfirmasi Langsung saat kedua konteks luring',
  {
    tag: ['@p0', '@chromium-mobile'],
    annotation: {
      type: 'req',
      description: 'FR-KLG-01 sampai 07, FR-PWA-06, FR-PWA-08, FR-PWA-09',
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

    const scan = new ScanScreen(consignor.page);
    await scan.open();
    await expectNoSevereA11yViolations(consignor.page);
    const drop = new StoreDropScreen(store.page);
    await drop.open(partnershipID);
    await drop.prepare('Roti Manis', 20);

    await store.context.setOffline(true);
    await consignor.context.setOffline(true);
    const challenge = await drop.challengeImage();
    await scan.scan(challenge);
    await expect(
      consignor.page.getByRole('heading', { name: /dicatat Warung Bu Sri/ }),
    ).toBeVisible();
    const code = await scan.approve();
    await drop.saveWithCode(code);
    await expect(store.page.getByText(/Tersimpan di antrean/)).toBeVisible();
    await expect(store.page.getByRole('link', { name: 'Antrean 1' })).toBeVisible();

    await store.context.setOffline(false);
    await consignor.context.setOffline(false);
    await store.page.getByRole('link', { name: 'Lihat antrean' }).click();
    await expect(store.page.getByText(/^Terkirim\. Dicatat/)).toBeVisible();
    await store.page.getByRole('link', { name: 'Tinjau' }).click();
    await expect(
      store.page.getByText('Dikonfirmasi langsung oleh Anton Wijaya', { exact: false }),
    ).toBeVisible();

    await consignor.page.goto(store.page.url().replace(/^https?:\/\/[^/]+/, ''));
    await expect(
      consignor.page.getByText('Dikonfirmasi langsung oleh Anton Wijaya', { exact: false }),
    ).toBeVisible();
    await expect(consignor.page.getByText(/diterima server/)).toBeVisible();
  },
);
