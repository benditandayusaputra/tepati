import { expect, test } from '../../fixtures/actors';
import { MONDAY, nextWibWeekdayAt, wibLocal, hoursLater } from '../../fixtures/dates';

test(
  'E2E-12 tutup darurat diumumkan lewat batas, roti kedaluwarsa saat tutup ditanggung toko',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'BR-JDW-07, BR-JDW-08, EC-88' },
  },
  async ({ asStore, asConsignor, factory, serverClock }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const monday = nextWibWeekdayAt(await serverClock.now(), MONDAY, 10);
    await serverClock.set(monday);
    await factory.openAllDay(store.organization.id);
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    const roti = await factory.product(consignor.organization.id, {
      name: 'Roti Manis',
      sku: 'ROT-0001',
      shelfLifeDays: 1,
    });
    await factory.terms(partnershipID, [
      { productID: roti, model: 'FIXED_DEPOSIT', retailPrice: 2000, depositPrice: 1750 },
    ]);
    await factory.stock(partnershipID, roti, 10);

    await serverClock.set(hoursLater(monday, 8));
    const page = store.page;
    await page.goto('/app/jadwal/tutup');
    await page.getByLabel('Jenis tutup').selectOption('EMERGENCY');
    await page.getByLabel('Mulai tutup').fill(wibLocal(hoursLater(monday, 14)));
    await page.getByLabel('Buka kembali').fill(wibLocal(hoursLater(monday, 38)));
    await page.getByLabel('Alasan').fill('Keluarga sakit');
    await page.getByRole('button', { name: 'Umumkan' }).click();
    await expect(page.getByText('Roti Mas Anton: Terlambat')).toBeVisible();

    await serverClock.set(hoursLater(monday, 48));
    await page.goto(`/app/hitung/baru?mitra=${partnershipID}`);
    await expect(page.getByText(/Barang kedaluwarsa saat toko tutup \(PT-/)).toBeVisible();
    await page.getByRole('button', { name: 'Kembalikan semua sisa' }).click();
    await expect(page.getByLabel('Alasan pengembalian Roti Manis')).toHaveValue(
      'EXPIRED_STORE_FAULT',
    );
    await page.getByRole('button', { name: 'Simpan Hitung Sisa' }).click();
    await expect(page.getByText('Rp17.500').first()).toBeVisible();
  },
);
