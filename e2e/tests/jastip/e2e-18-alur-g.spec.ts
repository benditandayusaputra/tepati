import { gotoReady, reloadReady } from '../../screens/hydration';
import { expect, test } from '../../fixtures/actors';
import { BuyerScreen, JastiperScreen } from '../../screens/jastip';

test(
  'E2E-18 Alur G jastiper tidak belanja, pengembalian dana lewat tempo, sesi dibekukan',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'BR-JST-42, BR-JST-43, BR-JST-46' },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.slow();
    const jastiper = await asJastiper({ ownerName: 'Bima Santoso', name: 'Jastip Bima' });
    const buyer = await asBuyer();
    const latecomer = await asBuyer();
    const path = await new JastiperScreen(jastiper.page).openSession(
      {
        title: 'Jastip Bandung ke Semarang',
        now: await serverClock.now(),
        scheme: 'DEPOSIT',
        quota: '10',
        items: [{ name: 'Keripik Tempe', estimate: '25000' }],
      },
      jastiper.user.password,
    );
    const dimas = new BuyerScreen(buyer.page);
    await dimas.fillOrder(path, [{ name: 'Keripik Tempe', qty: '3' }]);
    await dimas.sign(buyer.user.password);
    await expect(buyer.page.getByText('Menunggu pembayaran awal')).toBeVisible();
    await dimas.pay('Rp64.000');
    const orderPath = new URL(buyer.page.url()).pathname;
    await gotoReady(jastiper.page, orderPath);
    await jastiper.page.getByRole('button', { name: 'Uang diterima' }).click();
    await expect(jastiper.page.getByText('Siap dibelanjakan')).toBeVisible();

    await serverClock.advance('76h');
    await reloadReady(buyer.page);
    await expect(buyer.page.getByText(/Pengembalian dana Rp64\.000\s+paling lambat/)).toBeVisible();
    await expect(buyer.page.getByText(/Tidak tersedia/)).toBeVisible();

    await serverClock.advance('49h');
    await reloadReady(buyer.page);
    await expect(buyer.page.getByText(/Pengembalian dana Rp64\.000\s+lewat tempo/)).toBeVisible();

    await serverClock.advance('25h');
    await gotoReady(latecomer.page, path);
    await expect(latecomer.page.getByRole('alert')).toContainText('Sesi ini dibekukan sementara');
    await expect(latecomer.page.getByRole('button', { name: 'Hitung perkiraan' })).toHaveCount(0);
    await gotoReady(jastiper.page, '/app/jastip');
    await expect(jastiper.page.getByRole('alert')).toContainText(
      'Ada pengembalian dana lewat tempo',
    );
  },
);
