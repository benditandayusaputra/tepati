import { gotoReady, reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import {
  BuyerScreen,
  codeOf,
  ensureInApp,
  JastiperScreen,
  orderNumberOf,
} from '../../screens/jastip';
import { openFromMenu } from '../../screens/menu';

const DAYS_PAST_CLOCK_JUMP = 8;

test(
  'E2E-18 Alur G jastiper tidak belanja, pengembalian dana lewat tempo, sesi dibekukan',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'BR-JST-10, BR-JST-42, BR-JST-43, BR-JST-46' },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.slow();
    const jastiper = await asJastiper({ ownerName: 'Bima Santoso', name: 'Jastip Bima' });
    const buyer = await asBuyer();
    const latecomer = await asBuyer();
    const bima = new JastiperScreen(jastiper.page);
    const now = await serverClock.now();
    const items = [{ name: 'Keripik Tempe', estimate: '25000' }];
    const path = await bima.openSession(
      { title: 'Jastip Bandung ke Semarang', now, scheme: 'DEPOSIT', quota: '10', items },
      jastiper.user.password,
    );
    const laterPath = await bima.openSession(
      {
        title: 'Jastip Bandung ke Semarang gelombang 2',
        now,
        scheme: 'DEPOSIT',
        quota: '10',
        items,
        daysAhead: DAYS_PAST_CLOCK_JUMP,
      },
      jastiper.user.password,
    );
    const laterCard = latecomer.page
      .getByRole('listitem')
      .filter({ hasText: `Kode ${codeOf(laterPath)}` });

    const dimas = new BuyerScreen(buyer.page);
    await dimas.findSession(codeOf(path));
    await dimas.fillLines([{ name: 'Keripik Tempe', qty: '3' }]);
    await dimas.sign(buyer.user.password);
    await expect(buyer.page.getByText('Menunggu pembayaran awal')).toBeVisible();
    await dimas.pay('Rp64.000');
    await bima.confirmPaymentFromMoney(await orderNumberOf(buyer.page));
    await reloadReady(buyer.page);
    await expect(buyer.page.getByText('Siap dibelanjakan')).toBeVisible();

    await ensureInApp(latecomer.page);
    await openFromMenu(latecomer.page, 'Cari jastip');
    await expect(laterCard).toBeVisible();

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
    await gotoReady(latecomer.page, '/jastip');
    await expect(laterCard).toHaveCount(0);

    await gotoReady(jastiper.page, '/app');
    await openFromMenu(jastiper.page, 'Sesi');
    await expect(jastiper.page.getByRole('alert')).toContainText(
      'Ada pengembalian dana lewat tempo',
    );
    await expectNoSevereA11yViolations(jastiper.page);
  },
);
