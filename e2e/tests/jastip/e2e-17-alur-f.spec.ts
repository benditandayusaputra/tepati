import { gotoReady, reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { BookScreen } from '../../screens/buku';
import { BuyerScreen, JastiperScreen } from '../../screens/jastip';

const LONG_FLOW_MS = 240_000;

test(
  'E2E-17 Alur F jastip lengkap sampai ulasan dan jurnal jastiper AK-5',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: '17, J1, AK-5, BR-JST-38, BR-JST-43' },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.setTimeout(LONG_FLOW_MS);
    const jastiper = await asJastiper({ ownerName: 'Laras Pratiwi', name: 'Jastip Mbak Laras' });
    const buyer = await asBuyer();
    await new BookScreen(jastiper.page).activate();
    const laras = new JastiperScreen(jastiper.page);
    const path = await laras.openSession(
      {
        title: 'Jastip Malang ke Jakarta',
        now: await serverClock.now(),
        scheme: 'DEPOSIT',
        quota: '15',
        items: [
          { name: 'Keripik Tempe', estimate: '25000' },
          { name: 'Apel', estimate: '30000' },
          { name: 'Strudel', estimate: '55000' },
        ],
      },
      jastiper.user.password,
    );

    const dimas = new BuyerScreen(buyer.page);
    await dimas.fillOrder(path, [
      { name: 'Keripik Tempe', qty: '3', cap: '28000' },
      { name: 'Apel', qty: '2', cap: '35000' },
      { name: 'Strudel', qty: '1', cap: '60000' },
    ]);
    await expect(buyer.page.getByText('Rp290.400')).toBeVisible();
    await expect(buyer.page.getByText('Rp254.000')).toBeVisible();
    await expectNoSevereA11yViolations(buyer.page);
    await dimas.sign(buyer.user.password);
    await expect(buyer.page.getByText('Menunggu pembayaran awal')).toBeVisible();
    await dimas.pay('Rp127.000');
    const orderPath = new URL(buyer.page.url()).pathname;

    await gotoReady(jastiper.page, orderPath);
    await jastiper.page.getByRole('button', { name: 'Uang diterima' }).click();
    await expect(jastiper.page.getByText('Siap dibelanjakan')).toBeVisible();
    await laras.recordBought('Keripik Tempe', '3', '78000');
    await laras.recordBought('Apel', '2', '72000');
    await expect(jastiper.page.getByText(/Struk Rp72\.000 di atas batas/)).toBeVisible();
    await reloadReady(buyer.page);
    await buyer.page.getByRole('button', { name: 'Setujui Apel' }).click();
    await expect(buyer.page.getByText(/Terbeli, struk Rp72\.000/)).toBeVisible();
    await reloadReady(jastiper.page);
    await laras.recordUnavailable('Strudel');
    await laras.issueBill('48000');
    await expect(jastiper.page.getByText('Rp213.000')).toBeVisible();
    await expect(jastiper.page.getByText('Menunggu pihak lain.')).toBeVisible();

    await reloadReady(buyer.page);
    await buyer.page.getByRole('button', { name: 'Setujui tagihan' }).click();
    await expect(buyer.page.getByText('Bayar Rp86.000')).toBeVisible();
    await dimas.pay('Rp86.000');
    await reloadReady(jastiper.page);
    await jastiper.page.getByRole('button', { name: 'Uang diterima' }).click();
    await jastiper.page.getByLabel('Kurir').fill('JNE');
    await jastiper.page.getByLabel('Nomor resi').fill('JNE0123456789');
    await jastiper.page.getByRole('button', { name: 'Catat kirim' }).click();
    await expect(jastiper.page.getByText('Menunggu pihak lain.')).toBeVisible();
    await reloadReady(buyer.page);
    await buyer.page.getByRole('button', { name: 'Barang diterima' }).click();
    await buyer.page.getByLabel('Ulasan').fill('Rapi dan cepat.');
    await buyer.page.getByRole('button', { name: 'Kirim ulasan' }).click();
    await expect(buyer.page.getByText('Ulasan 5 bintang: Rapi dan cepat.')).toBeVisible();

    await gotoReady(jastiper.page, '/app/buku/laporan');
    const income = jastiper.page.getByRole('region', { name: 'Laporan Laba Rugi' });
    await expect(income).toContainText(/Pendapatan jasa titip\s*Rp15\.000/);
  },
);
