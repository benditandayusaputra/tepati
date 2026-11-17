import { expect, test } from '../../fixtures/actors';
import { SATURDAY, SUNDAY, nextWibWeekdayAt } from '../../fixtures/dates';
import { WaybillScreen } from '../../screens/titipan';

test(
  'E2E-11 tenggat 48 jam berhenti saat libur terjadwal, jam server dimajukan melewati libur',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'BR-JDW-05, BR-DRP-15' },
  },
  async ({ asStore, asConsignor, factory, serverClock }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Dedi Kurniawan', name: 'Toko Pak Dedi' });
    const consignor = await asConsignor({ ownerName: 'Rina Kartika', name: 'Keripik Bu Rina' });
    const saturday = nextWibWeekdayAt(await serverClock.now(), SATURDAY, 10);
    await serverClock.set(saturday);
    await consignor.page.clock.install({ time: saturday });
    await factory.openAllDayExcept(store.organization.id, [SUNDAY]);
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
    await waybill.addUnits('Keripik Pedas', 5);
    await waybill.sendByCourier('Budi');
    await expect(consignor.page.getByText('Dalam perjalanan', { exact: true })).toBeVisible();
    await waybill.markArrivedFromCourier();
    await expect(consignor.page.getByText('Surat Jalan ditandai tiba.')).toBeVisible();

    await serverClock.advance('49h');
    await consignor.page.reload();
    await expect(consignor.page.getByRole('img', { name: 'Status Sudah tiba' })).toBeVisible();

    await serverClock.advance('24h');
    await consignor.page.reload();
    await expect(consignor.page.getByRole('img', { name: 'Status Sesuai' })).toBeVisible();
  },
);
