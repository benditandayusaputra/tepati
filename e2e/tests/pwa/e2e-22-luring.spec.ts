import { gotoReady } from '../../screens/hydration';
import { manifestName, OfflineReceiptScreen, waitForServiceWorker } from '../../screens/pwa';
import { WaybillScreen } from '../../screens/titipan';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';

test.use({ serviceWorkers: 'allow' });

test(
  'E2E-22 PWA luring: antrean bukti terima berfoto dan Hitung Sisa, lalu bentrok STOCK_CHANGED',
  {
    tag: ['@p0', '@chromium-mobile'],
    annotation: {
      type: 'req',
      description: 'FR-PWA-01, FR-PWA-02, FR-PWA-04, FR-PWA-06, FR-PWA-08, BR-PWA-01, BR-PWA-04',
    },
  },
  async ({ asStore, asConsignor, factory }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    await factory.openAllDay(store.organization.id);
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

    const waybill = new WaybillScreen(consignor.page);
    await waybill.open(partnershipID);
    await waybill.addUnits('Roti Manis', 5);
    await waybill.sendByCourier('Budi');
    await expect(consignor.page.getByText('Dalam perjalanan', { exact: true })).toBeVisible();
    const dropID = consignor.page.url().split('/').pop() ?? '';

    const page = store.page;
    expect(await manifestName(page)).toBe('Tepati');
    await waitForServiceWorker(page);
    const countPath = `/app/hitung/baru?mitra=${partnershipID}`;
    await gotoReady(page, countPath);
    await gotoReady(page, `/app/titipan/${dropID}/terima`);

    await store.context.setOffline(true);
    await expect(page.getByRole('status').filter({ hasText: 'data terakhir' })).toBeVisible();
    const receipt = new OfflineReceiptScreen(page);
    await receipt.takePhotoWithoutSignal();
    await receipt.save();
    await expect(page.getByText(/Bukti terima tersimpan di antrean/)).toBeVisible();

    await gotoReady(page, countPath);
    await expect(page.getByRole('heading', { name: /Hitung Sisa Roti Mas Anton/ })).toBeVisible();
    await page.getByRole('button', { name: 'Simpan Hitung Sisa' }).click();
    await expect(page.getByText(/Hitung Sisa tersimpan di antrean/)).toBeVisible();
    await expect(page.getByRole('link', { name: 'Antrean 2' })).toBeVisible();
    await expectNoSevereA11yViolations(page);

    await store.context.setOffline(false);
    await page.getByRole('link', { name: /Antrean/ }).click();
    const receiptEntry = page.getByRole('listitem').filter({ hasText: 'Bukti terima' });
    await expect(receiptEntry.getByText(/^Terkirim\. Dicatat/)).toBeVisible();
    const countEntry = page.getByRole('listitem').filter({ hasText: 'Hitung Sisa' });
    await expect(countEntry.getByText(/^Ditolak server/)).toBeVisible();
    await expect(countEntry.getByRole('alert')).toHaveText(/Stok baru saja berubah/);

    await receiptEntry.getByRole('link', { name: 'Tinjau' }).click();
    await expect(page.getByRole('img', { name: /Foto terima/ })).toBeVisible();
  },
);
