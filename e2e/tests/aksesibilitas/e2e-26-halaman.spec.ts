import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { gotoReady } from '../../screens/hydration';
import { pressOn, tabTo } from '../../screens/keyboard';
import { TINY_PNG } from '../../screens/titipan';

test(
  'E2E-26 axe pada 22 halaman utama dan papan ketik pada Hitung Sisa dan Surat Jalan',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'NFR-12, 05-DESAIN bagian 9' },
  },
  async ({ page, asStore, asConsignor, factory }) => {
    test.slow();
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    await factory.openAllDay(store.organization.id);
    await factory.listing(store.organization.id, { latitude: -6.97, longitude: 110.42 });
    await factory.listing(consignor.organization.id, { latitude: -6.98, longitude: 110.41 });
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
    await factory.stock(partnershipID, roti, 10);

    const publicPaths = [
      '/',
      '/masuk',
      '/daftar',
      '/cek',
      '/cari/jastip',
      '/ketentuan',
      '/privasi',
      '/luring',
      `/t/${store.organization.slug}`,
      `/u/${consignor.organization.slug}`,
      `/p/${consignor.organization.slug}/ROT-0001`,
    ];
    const consignorPaths = ['/app', '/app/produk', '/app/mitra', '/app/antar', '/app/buku'];
    const storePaths = [
      '/app/tugas',
      '/app/stok',
      '/app/jadwal',
      '/app/setoran',
      '/app/antrean',
      '/app/pengaturan',
    ];
    const visits: [typeof page, string][] = [
      ...publicPaths.map((path): [typeof page, string] => [page, path]),
      ...consignorPaths.map((path): [typeof page, string] => [consignor.page, path]),
      ...storePaths.map((path): [typeof page, string] => [store.page, path]),
    ];
    expect(visits.length).toBe(22);
    for (const [visitor, path] of visits) {
      await gotoReady(visitor, path);
      await expect(visitor.getByRole('heading', { level: 1 }).first(), path).toBeVisible();
      await expectNoSevereA11yViolations(visitor);
    }

    await gotoReady(store.page, `/app/hitung/baru?mitra=${partnershipID}`);
    const minus = store.page.getByRole('button', { name: 'Kurangi Sisa fisik Roti Manis' });
    await pressOn(store.page, minus, 'Enter');
    await store.page.keyboard.press('Enter');
    await pressOn(
      store.page,
      store.page.getByRole('button', { name: 'Simpan Hitung Sisa' }),
      'Enter',
    );
    await expect(store.page).toHaveURL(/\/app\/hitung\/[0-9a-f-]{36}$/);
    await expect(store.page.getByRole('heading', { name: /di Warung Bu Sri/ })).toBeVisible();

    const waybill = consignor.page;
    await gotoReady(waybill, `/app/titipan/surat-jalan?mitra=${partnershipID}`);
    const plus = waybill.getByRole('button', { name: 'Tambah Jumlah Roti Manis' });
    await pressOn(waybill, plus, 'Enter');
    await waybill.keyboard.press('Enter');
    await tabTo(waybill, waybill.getByLabel('Ambil foto kirim'));
    const chooser = waybill.waitForEvent('filechooser');
    await waybill.keyboard.press('Enter');
    await (await chooser).setFiles({ name: 'foto.png', mimeType: 'image/png', buffer: TINY_PNG });
    await waybill.getByRole('img', { name: /Foto bukti/ }).waitFor();
    await pressOn(waybill, waybill.getByRole('button', { name: 'Kirim Surat Jalan' }), 'Enter');
    await expect(waybill.getByText('Dalam perjalanan', { exact: true })).toBeVisible();
  },
);
