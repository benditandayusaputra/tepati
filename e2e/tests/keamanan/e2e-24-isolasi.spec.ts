import { APP_URL } from '../../fixtures/env';
import { hoursLater, MONDAY, nextWibWeekdayAt, wibLocal } from '../../fixtures/dates';
import { expect, test } from '../../fixtures/actors';
import { BookScreen } from '../../screens/buku';
import { BuyerScreen, JastiperScreen } from '../../screens/jastip';

const WIDE_PERIOD = 'from=2020-01-01&to=2035-12-31';

test(
  'E2E-24 isolasi: pihak ketiga mendapat 404 untuk setiap jenis data milik usaha lain',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'BR-AUTHZ-02, BR-AUTHZ-08' },
  },
  async ({ asStore, asConsignor, asJastiper, asBuyer, factory, serverClock }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const outsider = await asConsignor({ ownerName: 'Dewi Lestari', name: 'Kue Bolu Dewi' });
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
    await new BookScreen(consignor.page).activate();
    await new BookScreen(outsider.page).activate();
    const dropID = await factory.stock(partnershipID, roti, 10);
    const countID = await factory.count({
      partnershipID,
      productID: roti,
      side: 'STORE',
      expected: 10,
      remaining: 4,
    });
    const documentID = await factory.offeredDocument({
      offererUserID: consignor.user.id,
      offererOrgID: consignor.organization.id,
      acceptorOrgID: store.organization.id,
      partnershipID,
    });

    const start = nextWibWeekdayAt(await serverClock.now(), MONDAY, 8);
    const plan = await consignor.page.request.post('/api/delivery-plans', {
      headers: { origin: APP_URL },
      data: {
        partnership_id: partnershipID,
        start_local: wibLocal(start),
        end_local: wibLocal(hoursLater(start, 1)),
        expected_items: 'Roti Manis 20',
        note: '',
      },
    });
    expect(plan.status()).toBe(200);
    const planID = ((await plan.json()) as { data: { id: string } }).data.id;
    const entries = await consignor.page.request.get(`/api/ledger/entries?${WIDE_PERIOD}`);
    const entryID =
      ((await entries.json()) as { data: { entries: { id: string }[] } }).data.entries[0]?.id ?? '';
    expect(entryID).not.toBe('');
    const material = await consignor.page.request.post('/api/ledger/materials', {
      headers: { origin: APP_URL },
      data: { name: 'Tepung terigu', unit: 'GRAM', kind: 'RAW' },
    });
    expect(material.status()).toBe(200);
    const materialID = ((await material.json()) as { data: { id: string } }).data.id;
    const asset = await consignor.page.request.post('/api/ledger/assets', {
      headers: { origin: APP_URL },
      data: {
        name: 'Oven',
        account: '1503',
        acquired_on: wibLocal(await serverClock.now()).slice(0, 10),
        cost: 6000000,
        residual: 0,
        useful_months: 48,
        method: 'STRAIGHT_LINE',
        paid_from: 'CASH',
      },
    });
    expect(asset.status()).toBe(200);
    const assetID = ((await asset.json()) as { data: { id: string } }).data.id;

    const jastiper = await asJastiper({ ownerName: 'Laras Pratiwi', name: 'Jastip Mbak Laras' });
    const buyer = await asBuyer();
    const jastipPath = await new JastiperScreen(jastiper.page).openSession(
      {
        title: 'Jastip Malang',
        now: await serverClock.now(),
        scheme: 'DEPOSIT',
        quota: '5',
        isMeetup: true,
        items: [{ name: 'Apel 1 kg', estimate: '30000' }],
      },
      jastiper.user.password,
    );
    const sessionID = jastiper.page.url().split('/').pop() ?? '';
    const ordering = new BuyerScreen(buyer.page);
    await ordering.fillOrder(jastipPath, [{ name: 'Apel 1 kg', qty: '1' }]);
    await ordering.sign(buyer.user.password);
    await expect(buyer.page.getByText('Menunggu pembayaran awal')).toBeVisible();
    const orderID = buyer.page.url().split('/').pop() ?? '';

    const privatePaths = [
      `partnerships/${partnershipID}`,
      `drops/${dropID}`,
      `counts/${countID}`,
      `documents/${documentID}`,
      `delivery-plans/${planID}`,
      `stock/partnerships/${partnershipID}`,
      `ledger/entries/${entryID}`,
      `ledger/products/${roti}/cost?commission_bps=2000`,
      `jastip/sessions/${sessionID}`,
      `jastip/orders/${orderID}`,
      `ledger/materials/${materialID}/movements`,
      `ledger/assets/${assetID}/schedule`,
      `jastip/sessions/${sessionID}/shopping`,
      `stock/partnerships/${partnershipID}/products/${roti}`,
    ];
    for (const path of privatePaths) {
      const response = await outsider.page.request.get(`/api/${path}`);
      expect(response.status(), path).toBe(404);
    }
    for (const list of ['drops', 'counts', 'settlements', 'disputes']) {
      const response = await outsider.page.request.get(`/api/${list}?mitra=${partnershipID}`);
      expect(response.status(), list).toBe(200);
      expect(((await response.json()) as { data: unknown[] }).data, list).toEqual([]);
    }
    const ownView = await consignor.page.request.get(`/api/ledger/entries/${entryID}`);
    expect(ownView.status()).toBe(200);
  },
);
