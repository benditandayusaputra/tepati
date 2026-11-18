import { gotoReady, reloadReady } from '../../screens/hydration';
import { expect, test } from '../../fixtures/actors';
import { wibLocal, wibMonthStart } from '../../fixtures/dates';
import { BookScreen } from '../../screens/buku';

const RUN_MINUTE = 31;
const HALF_MONTH_DAYS = 15;
const DAY_MS = 24 * 60 * 60 * 1000;
const NTPN = '0123456789ABCDEF';
const MONTH_LABEL = new Intl.DateTimeFormat('id-ID', {
  month: 'long',
  year: 'numeric',
  timeZone: 'UTC',
});

function monthLabelOf(at: Date): string {
  return MONTH_LABEL.format(new Date(`${wibLocal(at).slice(0, 7)}-01T00:00:00Z`));
}

test(
  'E2E-42 umur piutang dari Hitung Sisa, perkiraan PPh final pada tanggal 1, catat setor dengan NTPN',
  {
    tag: ['@p1', '@jam'],
    annotation: {
      type: 'req',
      description: 'FR-AKT-21, BR-AKT-41, BR-AKT-42, BR-AKT-44, INS-17, 18A.8',
    },
  },
  async ({ asStore, asConsignor, factory, serverClock }) => {
    test.slow();
    const started = await serverClock.now();
    const nextMonth = wibMonthStart(started, 1, RUN_MINUTE);
    const taxTitle = `Setor PPh final ${monthLabelOf(started)}`;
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
    await book.activate('Perseroan perorangan');
    await factory.stock(partnershipID, roti, 20);
    await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: 20,
      remaining: 2,
      returned: 2,
    });

    await gotoReady(page, '/app/buku/umur');
    await page.getByRole('tab', { name: 'Piutang' }).click();
    const party = page.getByRole('row', { name: /Warung Bu Sri/ });
    await expect(party).toContainText(/Rp31\.500\s*$/);

    await serverClock.set(
      new Date(Math.min(nextMonth.getTime(), started.getTime() + HALF_MONTH_DAYS * DAY_MS)),
    );
    await reloadReady(page);
    await serverClock.set(nextMonth);
    await gotoReady(page, '/app/buku');
    const heading = page.getByRole('heading', { name: taxTitle });
    await expect(heading).toBeVisible();
    await expect(page.getByRole('article').filter({ has: heading })).toContainText('Rp180');
    await page.getByRole('link', { name: /^Catat setor/ }).click();
    await expect(page.getByRole('heading', { name: 'PPh final UMKM' })).toBeVisible();

    await book.recordTaxPayment(NTPN);
    await expect(page.getByText(`${taxTitle} dicatat.`)).toBeVisible();
    await expect(page.getByRole('cell', { name: /^Disetor/ })).toBeVisible();
    await gotoReady(page, '/app/buku');
    await expect(page.getByRole('heading', { name: taxTitle })).toHaveCount(0);
  },
);
