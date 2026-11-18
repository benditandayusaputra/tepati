import { gotoReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { BookScreen } from '../../screens/buku';

test(
  'E2E-13 Alur K produksi dari resep, titipan, Hitung Sisa, jurnal AK-2, laporan seimbang, laba per toko',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: '18A.4, AK-1, AK-2, BR-AKT-32, BR-AKT-45' },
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
    const page = consignor.page;
    const book = new BookScreen(page);

    await book.activate();
    await expectNoSevereA11yViolations(page);
    await book.buyMaterial({
      name: 'Tepung terigu',
      unit: 'gram',
      content: '25000',
      price: '312500',
    });
    await book.buyMaterial({ name: 'Isian roti', unit: 'buah', content: '1', price: '35140' });
    await book.saveRecipe('Roti Manis', {
      yield: '40',
      conversion: '4000',
      lines: [
        { material: 'Tepung terigu (gram)', qty: '1000' },
        { material: 'Isian roti (buah)', qty: '1' },
      ],
    });
    await expect(page.getByText('HPP standar Rp1.291,00 per unit')).toBeVisible();
    await book.produce('1', '40', '4000');
    await expect(page.getByText('Produksi dicatat.')).toBeVisible();

    await factory.stock(partnershipID, roti, 20);
    await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: 20,
      remaining: 2,
      returned: 2,
    });

    await gotoReady(page, '/app/buku/jurnal');
    const countEntry = page.getByRole('article').filter({ hasText: /Hitung Sisa/ });
    await expect(countEntry.getByRole('cell', { name: 'Rp31.500' })).toBeVisible();
    await expect(countEntry.getByRole('cell', { name: 'Rp23.238' })).toBeVisible();
    await expect(countEntry.getByRole('cell', { name: 'Rp2.582' })).toBeVisible();

    await gotoReady(page, '/app/buku/laporan');
    await expect(
      page.getByText('Seimbang: aset sama dengan liabilitas ditambah ekuitas.'),
    ).toBeVisible();
    const income = page.getByRole('region', { name: 'Laporan Laba Rugi' });
    await expect(income).toContainText(/Laba bersih\s*Rp5\.680/);
    await expectNoSevereA11yViolations(page);

    await gotoReady(page, '/app/buku/mitra');
    await expect(
      page.getByText('Di Warung Bu Sri kamu untung 15,8% pada periode ini.'),
    ).toBeVisible();
    await expect(page.getByRole('row', { name: /^Laba\s/ })).toContainText('5.680');
  },
);
