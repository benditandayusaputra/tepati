import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { CountScreen, DisputeScreen } from '../../screens/sanggahan';

test(
  'E2E-05 Alur D tolak Hitung Sisa, koreksi diterima, Setoran susulan Rp1.750',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'FR-DSP-01 sampai 07, spesifikasi 15.6, BR-STL-20' },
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
    await factory.stock(partnershipID, roti, 20);
    const countID = await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: 20,
      remaining: 2,
      returned: 2,
    });

    const consignorCount = new CountScreen(consignor.page);
    await consignorCount.open(countID);
    await consignorCount.startRejection();
    await consignorCount.reject({
      reason: 'Jumlah dikembalikan tidak sesuai',
      measure: 'Jumlah dikembalikan yang benar',
      productName: 'Roti Manis',
      proposed: 1,
      note: 'Saat mengambil retur saya hanya menerima satu roti.',
    });
    await expect(consignor.page.getByRole('link', { name: /^Sanggahan SG-/ })).toBeVisible();

    await store.page.goto('/app/setoran');
    await expect(store.page.getByRole('row', { name: /Rp31\.500/ }).first()).toBeVisible();

    const storeCount = new CountScreen(store.page);
    await storeCount.open(countID);
    await storeCount.openDispute();
    await expectNoSevereA11yViolations(store.page);
    await new DisputeScreen(store.page).acceptProposal(store.user.password);
    await expect(store.page.getByText('Usulan diterima. Koreksi berlaku.')).toBeVisible();
    await expect(
      store.page.getByRole('heading', { name: 'Berita Acara Penyelesaian Sanggahan' }),
    ).toBeVisible();
    await expect(store.page.getByText(/Dokumen Koreksi KR-/)).toBeVisible();

    await consignor.page.goto('/app/setoran');
    await expect(consignor.page.getByRole('row', { name: /Rp1\.750/ }).first()).toBeVisible();
    await expect(consignor.page.getByRole('row', { name: /Rp31\.500/ }).first()).toBeVisible();
  },
);
