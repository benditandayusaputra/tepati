import { gotoReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { BookScreen } from '../../screens/buku';

test(
  'E2E-43 Buku untuk toko dan jastiper: menu, ringkasan, catatan khusus peran',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: '18A, 18A.8 butir 5 dan 6, FR-AKT-14' },
  },
  async ({ asStore, asConsignor, asJastiper, factory }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const page = store.page;
    await new BookScreen(page).activate();
    const mainNav = page.getByRole('navigation', { name: 'Navigasi utama' });
    await expect(mainNav.getByRole('link', { name: 'Ringkasan buku' })).toBeVisible();
    const menu = page.getByRole('navigation', { name: 'Menu buku' });
    await expect(menu.getByRole('link', { name: /^PPh final/ })).toBeVisible();
    await expect(menu.getByRole('link', { name: /^Umur piutang dan utang/ })).toBeVisible();
    await expect(menu.getByRole('link', { name: /^Bahan/ })).toHaveCount(0);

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

    await gotoReady(page, '/app/buku/laporan');
    await page.getByRole('tab', { name: 'Catatan' }).click();
    const notes = page.getByRole('region', { name: 'Catatan atas Laporan Keuangan' });
    await expect(notes).toContainText('Barang titipan pihak lain');
    await expect(page.getByRole('row', { name: /Roti Mas Anton/ })).toHaveText(
      /Roti Mas Anton\s*20\s*Rp/,
    );
    await expectNoSevereA11yViolations(page);

    const jastiper = await asJastiper({ ownerName: 'Laras Pratiwi', name: 'Jastip Mbak Laras' });
    const jastiperPage = jastiper.page;
    await new BookScreen(jastiperPage).activate();
    await expect(jastiperPage.getByText('Kas dan bank', { exact: true })).toBeVisible();
    await expectNoSevereA11yViolations(jastiperPage);
    await gotoReady(jastiperPage, '/app/buku/laporan');
    await jastiperPage.getByRole('tab', { name: 'Catatan' }).click();
    const jastiperNotes = jastiperPage.getByRole('region', {
      name: 'Catatan atas Laporan Keuangan',
    });
    await expect(jastiperNotes).toContainText('Titipan dana pemesan per sesi');
    await expectNoSevereA11yViolations(jastiperPage);
  },
);
