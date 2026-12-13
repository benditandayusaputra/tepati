import { APP_URL } from '../../fixtures/env';
import { expect, test } from '../../fixtures/actors';
import { confirmIdentity } from '../../screens/ajuan';
import { gotoReady } from '../../screens/hydration';

const IMAGE_PAYLOAD = '<img src=x onerror="window.__serangan=1">Roti';
const SCRIPT_PAYLOAD = '<script>window.__serangan=1</script>Manis';

test(
  'E2E-25 keamanan: muatan skrip tampil sebagai teks, tulis lintas asal ditolak, rekening baru masuk masa tenang',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'Spesifikasi 26.7, BR-ORG-09, EC-29' },
  },
  async ({ asStore, asConsignor, factory }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const dialogs: string[] = [];
    for (const page of [store.page, consignor.page])
      page.on('dialog', (d) => dialogs.push(d.message()));

    const created = await consignor.page.request.post('/api/products', {
      headers: { origin: APP_URL },
      data: {
        name: IMAGE_PAYLOAD,
        category_code: 'ROTI_KUE_BASAH',
        unit: 'bungkus',
        description: SCRIPT_PAYLOAD,
        composition: SCRIPT_PAYLOAD,
        shelf_life_days: 2,
        suggested_retail_price: 2000,
      },
    });
    expect(created.status()).toBe(200);
    const product = ((await created.json()) as { data: { id: string; sku: string } }).data;

    const forged = await consignor.page.request.post('/api/products', {
      headers: { origin: 'https://penyerang.contoh' },
      data: { name: 'Roti Palsu', category_code: 'ROTI_KUE_BASAH', unit: 'bungkus' },
    });
    expect(forged.status()).toBe(403);

    const publicPage = await consignor.context.newPage();
    const response = await publicPage.goto(`/p/${consignor.organization.slug}/${product.sku}`);
    expect(response?.headers()['content-security-policy'] ?? '').toContain("script-src 'self'");
    await expect(publicPage.getByRole('heading', { level: 1 })).toHaveText(IMAGE_PAYLOAD);
    await expect(publicPage.getByText(SCRIPT_PAYLOAD).first()).toBeVisible();
    await gotoReady(consignor.page, `/app/produk/${product.id}`);
    await expect(consignor.page.getByRole('main').getByText(IMAGE_PAYLOAD).first()).toBeVisible();
    for (const page of [publicPage, consignor.page]) {
      expect(await page.evaluate(() => '__serangan' in window)).toBe(false);
    }

    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    await factory.terms(partnershipID, [
      { productID: product.id, model: 'FIXED_DEPOSIT', retailPrice: 2000, depositPrice: 1750 },
    ]);
    await factory.stock(partnershipID, product.id, 10);
    await factory.count({
      partnershipID,
      productID: product.id,
      side: 'STORE',
      expected: 10,
      remaining: 4,
    });

    await gotoReady(consignor.page, '/app/usaha/pembayaran');
    await consignor.page.getByLabel('Nama bank').fill('Bank Contoh');
    await consignor.page.getByLabel('Nomor rekening').fill('1234567890');
    await consignor.page.getByLabel('Nama pemilik rekening').fill('Anton Wijaya');
    await consignor.page.getByRole('button', { name: 'Tambah cara bayar' }).click();
    const dialog = consignor.page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    const added = consignor.page.getByText(/Cara bayar ditambahkan/);
    await dialog.or(added).first().waitFor();
    if (await dialog.isVisible()) await confirmIdentity(consignor.page, consignor.user.password);
    await expect(added).toBeVisible();
    await expect(consignor.page.getByText(/Masa tenang sampai/)).toBeVisible();

    await gotoReady(store.page, '/app/setoran');
    await store.page.getByRole('link', { name: /ST-/ }).first().click();
    await store.page
      .getByLabel('Cara bayar')
      .selectOption({ label: 'Transfer bank Bank Contoh Anton Wijaya' });
    const acknowledgement = store.page.getByLabel(/Rekening ini baru diganti/);
    await expect(acknowledgement).toBeVisible();
    await store.page.getByRole('button', { name: 'Catat bayar' }).click();
    await expect(store.page.getByRole('alert')).toHaveText(/Centang pernyataan/);
    expect(dialogs).toEqual([]);
  },
);
