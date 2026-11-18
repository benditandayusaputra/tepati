import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { CountScreen } from '../../screens/sanggahan';

test(
  'E2E-07 sanggahan berjenis nilai diam 72 jam naik ke Butuh penyelesaian lalu ditutup 14 hari',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'BR-DSP-05, BR-DSP-06, BR-DSP-07, FR-DSP-07' },
  },
  async ({ asStore, asConsignor, factory, serverClock }) => {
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
    await factory.stock(partnershipID, roti, 20);
    const countID = await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: 20,
      remaining: 10,
    });

    const count = new CountScreen(consignor.page);
    await count.open(countID);
    await count.startRejection();
    await count.reject({
      reason: 'Sisa tidak sesuai',
      measure: 'Sisa fisik yang benar',
      productName: 'Roti Manis',
      proposed: 2,
      note: 'Saat saya datang, sisa di rak hanya dua bungkus.',
    });
    await count.openDispute();
    await expect(consignor.page.getByText(/Naik ke Butuh penyelesaian dalam/)).toBeVisible();
    await expectNoSevereA11yViolations(consignor.page);

    await serverClock.advance('73h');
    await consignor.page.reload();
    await expect(consignor.page.getByText(/^Butuh penyelesaian\./)).toBeVisible();
    await expect(consignor.page.getByText(/Catatan asli berlaku dalam/)).toBeVisible();

    await serverClock.advance('337h');
    await consignor.page.reload();
    await expect(consignor.page.getByText(/^Ditutup tanpa kesepakatan\./)).toBeVisible();
    await expect(
      consignor.page.getByRole('heading', { name: 'Berita Acara Penyelesaian Sanggahan' }),
    ).toBeVisible();
    await expect(consignor.page.getByText(/Disegel dengan kode/)).toBeVisible();

    await store.page.goto('/app/setoran');
    await expect(store.page.getByRole('row', { name: /Rp17\.500/ }).first()).toBeVisible();
  },
);
