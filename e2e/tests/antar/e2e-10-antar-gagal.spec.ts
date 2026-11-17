import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { SettlementScreen } from '../../screens/sanggahan';
import { takePhoto } from '../../screens/titipan';

const NEAR_STORE = { latitude: -6.9667, longitude: 110.4167 };

test(
  'E2E-10 antar gagal karena toko tutup tanpa pengumuman, toko diam 72 jam, kompensasi masuk Setoran',
  {
    tag: ['@p0', '@jam'],
    annotation: {
      type: 'req',
      description: 'FR-ANT-06, BR-ANT-05 sampai 07, BR-STL-23, FR-STL-17',
    },
  },
  async ({ asStore, asConsignor, factory, serverClock }) => {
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
    await factory.stock(partnershipID, roti, 20);
    await consignor.context.grantPermissions(['geolocation']);
    await consignor.context.setGeolocation(NEAR_STORE);

    await consignor.page.goto('/app/antar');
    await consignor.page.getByRole('link', { name: 'Catat antar gagal' }).click();
    await expectNoSevereA11yViolations(consignor.page);
    await takePhoto(consignor.page, 'Ambil foto di lokasi');
    await consignor.page.getByRole('button', { name: 'Simpan catatan antar gagal' }).click();
    await expect(consignor.page.getByText('Menunggu tanggapan toko 72 jam')).toBeVisible();
    await expect(consignor.page.getByText('Biaya antar gagal Rp10.000')).toBeVisible();

    await serverClock.advance('73h');
    await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: 20,
      remaining: 10,
    });
    const settlement = new SettlementScreen(store.page);
    await settlement.openFirst();
    await expect(store.page.getByText('Kompensasi antar gagal')).toBeVisible();
    await expect(store.page.getByText('Rp27.500').first()).toBeVisible();
  },
);
