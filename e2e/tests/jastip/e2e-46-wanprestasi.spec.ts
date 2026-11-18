import { reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { BuyerScreen, codeOf, JastiperScreen, orderNumberOf } from '../../screens/jastip';

const LONG_FLOW_MS = 240_000;
const TITLE = 'Jastip Malang ke Bekasi';

test(
  'E2E-46 Pemesan tidak melunasi 7 hari, jastiper menyatakan wanprestasi kasus J5',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'BR-JST-51, EC-50, J5, AK-6' },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.setTimeout(LONG_FLOW_MS);
    const jastiper = await asJastiper({ ownerName: 'Laras Pratiwi', name: 'Jastip Laras Bekasi' });
    const buyer = await asBuyer();
    const laras = new JastiperScreen(jastiper.page);
    const path = await laras.openSession(
      {
        title: TITLE,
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
    await dimas.findSession(codeOf(path));
    await dimas.fillLines([
      { name: 'Keripik Tempe', qty: '3', cap: '28000' },
      { name: 'Apel', qty: '2', cap: '35000' },
      { name: 'Strudel', qty: '1', cap: '60000' },
    ]);
    await dimas.sign(buyer.user.password);
    await dimas.pay('Rp127.000');
    const number = await orderNumberOf(buyer.page);
    await laras.confirmPaymentFromMoney(number);

    await laras.openShopping(TITLE);
    await laras.recordBought(`Keripik Tempe ${number}`, '3', '78000');
    await laras.recordBought(`Apel ${number}`, '2', '72000');
    await expect(jastiper.page.getByText('Menunggu persetujuan', { exact: true })).toBeVisible();
    await reloadReady(buyer.page);
    await buyer.page.getByRole('button', { name: 'Setujui Apel' }).click();
    await expect(buyer.page.getByText(/Terbeli, struk Rp72\.000/)).toBeVisible();
    await reloadReady(jastiper.page);
    await laras.recordUnavailable(`Strudel ${number}`);
    await expect(jastiper.page.getByText('Tidak tersedia', { exact: true })).toBeVisible();
    await jastiper.page.getByRole('link', { name: number, exact: true }).first().click();
    await laras.issueBill('48000');
    await expect(jastiper.page.getByText('Rp213.000')).toBeVisible();
    await reloadReady(buyer.page);
    await buyer.page.getByRole('button', { name: 'Setujui tagihan' }).click();
    await expect(buyer.page.getByText('Bayar Rp86.000')).toBeVisible();

    await reloadReady(jastiper.page);
    await expect(jastiper.page.getByText(/Nyatakan wanprestasi bisa dipakai mulai/)).toBeVisible();
    await serverClock.advance('169h');
    await reloadReady(jastiper.page);
    await jastiper.page.getByRole('button', { name: 'Nyatakan wanprestasi' }).click();
    const dialog = jastiper.page.getByRole('dialog', { name: 'Nyatakan pemesan wanprestasi?' });
    await expect(dialog).toContainText('upah Rp15.000');
    await expect(dialog).toContainText('kompensasi Rp15.000');
    await expect(dialog).toContainText('Sisa Rp97.000');
    await expectNoSevereA11yViolations(jastiper.page);
    await dialog.getByRole('button', { name: 'Nyatakan wanprestasi' }).click();
    const timeline = jastiper.page.getByRole('list', { name: 'Linimasa pesanan' });
    await expect(timeline.getByText('Wanprestasi pemesan', { exact: true })).toBeVisible();

    await reloadReady(buyer.page);
    await expect(buyer.page.getByText(/Pengembalian dana Rp97\.000\s+paling lambat/)).toBeVisible();
    await expectNoSevereA11yViolations(buyer.page);
  },
);
