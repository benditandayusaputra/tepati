import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { CountScreen, SettlementScreen } from '../../screens/sanggahan';

const HOUR_MS = 3_600_000;
const SUNDAY = 0;
const SUNDAY_EVENING_UTC_HOUR = 13;
const MONDAY_RUN_AFTER_MS = 4 * HOUR_MS + 10 * 60_000;

function nextSundayEvening(now: Date): Date {
  const at = new Date(now);
  at.setUTCHours(SUNDAY_EVENING_UTC_HOUR, 0, 0, 0);
  while (at.getUTCDay() !== SUNDAY || at <= now) at.setTime(at.getTime() + 24 * HOUR_MS);
  return at;
}

test(
  'E2E-06 Alur E tolak Setoran mingguan, Setoran pengganti karena sanggahan toko',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'Spesifikasi 14.4, BR-STL-18 sampai 22' },
  },
  async ({ asStore, asConsignor, factory, serverClock }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Dedi Kurniawan', name: 'Toko Pak Dedi' });
    const consignor = await asConsignor({ ownerName: 'Rina Kartika', name: 'Keripik Bu Rina' });
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    const roti = await factory.product(consignor.organization.id, {
      name: 'Roti Manis',
      sku: 'ROT-0001',
    });
    await factory.terms(
      partnershipID,
      [{ productID: roti, model: 'FIXED_DEPOSIT', retailPrice: 2000, depositPrice: 1750 }],
      'WEEKLY',
    );
    const sunday = nextSundayEvening(await serverClock.now());
    await serverClock.set(sunday);
    await factory.stock(partnershipID, roti, 20);
    const line = { partnershipID, productID: roti };
    await factory.count({ ...line, side: 'CONSIGNOR', expected: 20, remaining: 17 });
    await factory.count({ ...line, side: 'STORE', expected: 17, remaining: 12 });
    await serverClock.set(new Date(sunday.getTime() + MONDAY_RUN_AFTER_MS));

    const consignorSettlement = new SettlementScreen(consignor.page);
    await consignorSettlement.openFirst();
    await expect(consignor.page.getByText('Rp14.000').first()).toBeVisible();
    await consignorSettlement.startRejection();
    await expectNoSevereA11yViolations(consignor.page);
    await consignor.page.getByRole('link', { name: /^Tolak hitungan/ }).click();
    await new CountScreen(consignor.page).reject({
      reason: 'Sisa tidak sesuai',
      measure: 'Sisa fisik yang benar',
      productName: 'Roti Manis',
      proposed: 11,
      note: 'Hitungan Minggu malam, sisa di rak hanya sebelas.',
    });
    await expect(consignor.page.getByRole('link', { name: /^Sanggahan SG-/ })).toBeVisible();

    const storeSettlement = new SettlementScreen(store.page);
    await storeSettlement.openFirst();
    await store.page.getByRole('button', { name: 'Sanggah nilai Setoran' }).click();
    await store.page.getByRole('link', { name: /^Tolak hitungan/ }).click();
    await new CountScreen(store.page).rejectWithoutProposal({
      reason: 'Lainnya',
      note: 'Catatan penitip tidak sesuai dengan buku penjualan toko.',
    });
    await expect(store.page.getByRole('link', { name: /^Sanggahan SG-/ })).toBeVisible();

    await store.page.goto('/app/setoran');
    await expect(store.page.getByRole('row', { name: /Rp8\.750/ }).first()).toBeVisible();
    await expect(store.page.getByRole('cell', { name: 'Diganti', exact: true })).toBeVisible();
  },
);
