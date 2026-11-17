import { expect, test } from '../../fixtures/actors';
import { BuyerScreen, JastiperScreen } from '../../screens/jastip';

test(
  'E2E-19 batas dana titipan tepat di batas, lalu dua pemesan berebut kuota terakhir',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'BR-JST-02, BR-JST-21, EC-33, EC-34' },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.slow();
    const jastiper = await asJastiper({ ownerName: 'Citra Ayu', name: 'Jastip Citra' });
    const [first, second, racerOne, racerTwo] = await Promise.all([
      asBuyer(),
      asBuyer(),
      asBuyer(),
      asBuyer(),
    ]);
    const citra = new JastiperScreen(jastiper.page);
    const now = await serverClock.now();
    const trustPath = await citra.openSession(
      {
        title: 'Jastip kamera Jakarta',
        now,
        scheme: 'FULL_UPFRONT',
        quota: '5',
        isMeetup: true,
        feePercent: '25',
        items: [
          { name: 'Kamera', estimate: '800000' },
          { name: 'Gantungan kunci', estimate: '8000' },
        ],
      },
      jastiper.user.password,
    );
    const buyerOne = new BuyerScreen(first.page);
    await buyerOne.fillOrder(trustPath, [{ name: 'Kamera', qty: '1' }]);
    await expect(first.page.getByText('Rp1.000.000').first()).toBeVisible();
    await buyerOne.sign(first.user.password);
    await expect(first.page.getByText('Menunggu pembayaran awal')).toBeVisible();
    await buyerOne.pay('Rp1.000.000');

    const buyerTwo = new BuyerScreen(second.page);
    await buyerTwo.fillOrder(trustPath, [{ name: 'Gantungan kunci', qty: '1' }]);
    await buyerTwo.sign(second.user.password);
    await expect(second.page.getByRole('alert')).toContainText(
      'Jastiper ini sedang mencapai batas dana titipannya.',
    );

    const racePath = await citra.openSession(
      {
        title: 'Jastip kaos Bandung',
        now,
        scheme: 'PAY_ON_HANDOVER',
        quota: '1',
        isMeetup: true,
        items: [{ name: 'Kaos', estimate: '50000' }],
      },
      jastiper.user.password,
    );
    const racers = [new BuyerScreen(racerOne.page), new BuyerScreen(racerTwo.page)];
    await Promise.all(
      racers.map((racer) => racer.fillOrder(racePath, [{ name: 'Kaos', qty: '1' }])),
    );
    await Promise.all([
      racers[0]?.sign(racerOne.user.password),
      racers[1]?.sign(racerTwo.user.password),
    ]);
    const countOnBoth = async (text: string) =>
      (await racerOne.page.getByText(text).count()) + (await racerTwo.page.getByText(text).count());
    await expect.poll(() => countOnBoth('Siap dibelanjakan')).toBe(1);
    await expect.poll(() => countOnBoth('Kuota sesi ini sudah penuh.')).toBe(1);
  },
);
