import { randomUUID } from 'node:crypto';
import { gotoReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';

const SEMARANG = { latitude: -6.9667, longitude: 110.4167 };
const KM_IN_DEGREES = 1 / 111;
const RUN_TAG_LENGTH = 8;
const BLANK_TILE = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=',
  'base64',
);
const PHONE_VIEWPORT = { width: 390, height: 844 };
const MAP_TILE_HOSTS = /openstreetmap\.org|cartocdn\.com|arcgisonline\.com/;

test(
  'E2E-54 Tamu mencari mitra di galeri dan peta lalu diarahkan masuk untuk bekerja sama',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-DIR-01, FR-DIR-02, FR-DIR-03, FR-DIR-10, FR-DIR-11, FR-DIR-12, BR-DIR-01',
    },
  },
  async ({ asStore, asConsignor, factory, page }) => {
    const runTag = randomUUID().slice(0, RUN_TAG_LENGTH);
    const store = await asStore({ ownerName: 'Sri Rahayu', name: `Warung Sri ${runTag}` });
    const consignor = await asConsignor({ ownerName: 'Rini Astuti', name: `Dapur Rini ${runTag}` });
    await factory.listing(store.organization.id, {
      latitude: SEMARANG.latitude + 1.5 * KM_IN_DEGREES,
      longitude: SEMARANG.longitude,
      storeKind: 'WARUNG',
      categories: ['ROTI_KUE_BASAH'],
    });
    await factory.listing(consignor.organization.id, SEMARANG);
    await factory.product(consignor.organization.id, { name: `Bakpia ${runTag}`, sku: 'BKP-0001' });
    let tileRequests = 0;
    await page.route(MAP_TILE_HOSTS, (route) => {
      tileRequests += 1;
      return route.fulfill({ status: 200, contentType: 'image/png', body: BLANK_TILE });
    });

    await gotoReady(page, '/');
    const search = page.getByRole('region', { name: 'Cari mitra di sekitar Anda' });
    await search.getByRole('link', { name: /^Cari penitip/ }).click();
    await expect(page).toHaveURL(/\/cari\/penitip$/);
    await page.getByRole('link', { name: 'Kembali ke halaman sebelumnya' }).click();
    await expect(page).toHaveURL(/\/$/);
    await search.getByRole('link', { name: /^Cari penitip/ }).click();
    await expect(page).toHaveURL(/\/cari\/penitip$/);
    await page.getByLabel('Cari penitip atau produk').fill(`Bakpia ${runTag}`);
    await page.getByRole('button', { name: 'Terapkan filter' }).click();
    await expect(page).toHaveURL(/\/cari\/penitip\?.*q=Bakpia/);
    await page.getByRole('button', { name: consignor.organization.name, exact: true }).click();
    const consignorDetail = page.getByRole('dialog', { name: consignor.organization.name });
    await expect(consignorDetail).toContainText(`Bakpia ${runTag}`);
    await expect(consignorDetail.getByRole('link', { name: 'Ajak kerja sama' })).toHaveAttribute(
      'href',
      /^\/masuk\?ke=/,
    );
    await test
      .info()
      .attach('galeri-penitip', { body: await page.screenshot(), contentType: 'image/png' });
    await page.keyboard.press('Escape');

    const origin = `asal=perangkat&lat=${SEMARANG.latitude}&lng=${SEMARANG.longitude}`;
    await gotoReady(page, `/cari/toko?q=${runTag}&${origin}&tampilan=peta`);
    await expect(page.getByRole('application', { name: /Peta lokasi mitra/ })).toBeVisible();
    await expect.poll(() => tileRequests).toBeGreaterThan(0);
    await expect(page.getByText('1,5 km').first()).toBeVisible();
    await page
      .getByRole('button', { name: new RegExp(`Toko, ${store.organization.name}`) })
      .click();
    const storeDetail = page.getByRole('dialog', { name: store.organization.name });
    const proposal = storeDetail.getByRole('link', { name: 'Ajukan kerja sama' });
    await expect(proposal).toHaveAttribute('href', /^\/masuk\?ke=%2Fapp%2Fajuan%2Fbaru/);
    await test.info().attach('peta-toko', {
      body: await page.screenshot({ fullPage: true }),
      contentType: 'image/png',
    });
    await page.keyboard.press('Escape');
    await expectNoSevereA11yViolations(page);

    await gotoReady(page, `/cari/toko?q=${runTag}&${origin}`);
    await page.getByRole('button', { name: store.organization.name, exact: true }).click();
    await page
      .getByRole('dialog', { name: store.organization.name })
      .getByRole('link', { name: 'Ajukan kerja sama' })
      .click();
    await expect(page).toHaveURL(/\/masuk\?ke=/);

    await page.setViewportSize(PHONE_VIEWPORT);
    await gotoReady(page, `/cari/toko?q=${runTag}&${origin}`);
    await expect(
      page.getByRole('heading', { name: store.organization.name, level: 3 }),
    ).toBeVisible();
    await test.info().attach('galeri-hp', {
      body: await page.screenshot({ fullPage: true }),
      contentType: 'image/png',
    });
  },
);
