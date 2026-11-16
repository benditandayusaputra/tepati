import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { ReceiptScreen, WaybillScreen } from '../../screens/titipan';

const NOTIFICATION_DEADLINE_MS = 3_000;

test(
  'E2E-09 Alur J Surat Jalan lewat kurir, tiba lewat foto kurir, bukti terima berselisih, sanggahan',
  {
    tag: ['@p0', '@chromium-mobile', '@chromium'],
    annotation: { type: 'req', description: 'FR-DRP-14 sampai 20, BR-DRP-19, EC-82, FR-NTF-02' },
  },
  async ({ asStore, asConsignor, factory }) => {
    const store = await asStore({ ownerName: 'Dedi Kurniawan', name: 'Toko Pak Dedi' });
    const consignor = await asConsignor({ ownerName: 'Rina Kartika', name: 'Keripik Bu Rina' });
    await factory.openAllDay(store.organization.id);
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    const keripik = await factory.product(consignor.organization.id, {
      name: 'Keripik Pedas',
      sku: 'KER-0001',
      category: 'KERIPIK_KERUPUK',
      shelfLifeDays: 60,
    });
    await factory.terms(partnershipID, [
      { productID: keripik, model: 'COMMISSION', retailPrice: 15000, commissionBps: 2000 },
    ]);

    const waybill = new WaybillScreen(consignor.page);
    await waybill.open(partnershipID);
    await expectNoSevereA11yViolations(consignor.page);
    await waybill.addUnits('Keripik Pedas', 5);
    await waybill.sendByCourier('Budi');
    await expect(consignor.page.getByText('Dalam perjalanan', { exact: true })).toBeVisible();
    const dropID = consignor.page.url().split('/').pop() ?? '';

    await store.page.goto('/app');
    await waybill.markArrivedFromCourier();
    await expect(consignor.page.getByText('Surat Jalan ditandai tiba.')).toBeVisible();
    await expect(store.page.getByRole('alert').filter({ hasText: /tiba/ })).toBeVisible({
      timeout: NOTIFICATION_DEADLINE_MS,
    });

    const receipt = new ReceiptScreen(store.page);
    await receipt.open(dropID);
    await expectNoSevereA11yViolations(store.page);
    await receipt.receiveShort('Keripik Pedas', 1, 'Kemasan rusak');
    await expect(store.page.getByRole('img', { name: 'Status Disanggah' })).toBeVisible();

    await consignor.page.reload();
    await expect(consignor.page.getByRole('heading', { name: 'Foto bukti' })).toBeVisible();
    await expect(consignor.page.getByRole('img', { name: /Foto kirim/ })).toBeVisible();
    await expect(consignor.page.getByRole('img', { name: /Foto terima/ })).toBeVisible();
    await expect(consignor.page.getByRole('img', { name: /Foto dari kurir/ })).toBeVisible();
    const log = consignor.page.getByRole('region', { name: 'Log perjalanan barang' });
    await expect(log.getByText('Diterima toko')).toBeVisible();
    await expect(log.getByText('Disanggah')).toBeVisible();
  },
);
