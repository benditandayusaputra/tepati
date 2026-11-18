import { reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { BookScreen } from '../../screens/buku';
import { BuyerScreen, codeOf, JastiperScreen, orderNumberOf } from '../../screens/jastip';
import { openFromMenu } from '../../screens/menu';

const LONG_FLOW_MS = 300_000;
const TITLE = 'Jastip Malang ke Jakarta';

test(
  'E2E-17 Alur F jastip lengkap sampai ulasan dan jurnal jastiper AK-5',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: '17, J1, AK-5, BR-JST-38, BR-JST-43, FR-JST-50, FR-JST-51, BR-JST-61',
    },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.setTimeout(LONG_FLOW_MS);
    const jastiper = await asJastiper({ ownerName: 'Laras Pratiwi', name: 'Jastip Mbak Laras' });
    const buyer = await asBuyer();
    await new BookScreen(jastiper.page).activate();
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
    await expect(buyer.page.getByText('Rp290.400')).toBeVisible();
    await expect(buyer.page.getByText('Rp254.000')).toBeVisible();
    await expectNoSevereA11yViolations(buyer.page);
    await dimas.sign(buyer.user.password);
    await expect(buyer.page.getByText('Menunggu pembayaran awal')).toBeVisible();
    await dimas.pay('Rp127.000');
    const number = await orderNumberOf(buyer.page);

    await openFromMenu(jastiper.page, 'Uang');
    await expect(jastiper.page.getByRole('heading', { name: 'Uang jastip' })).toBeVisible();
    await expect(jastiper.page.getByText(`${number}, `).first()).toBeVisible();
    await expectNoSevereA11yViolations(jastiper.page);
    await laras.confirmPaymentFromMoney(number);

    await openFromMenu(jastiper.page, 'Belanja');
    await expect(jastiper.page.getByRole('link', { name: `Belanja ${TITLE}` })).toBeVisible();
    await expectNoSevereA11yViolations(jastiper.page);
    await laras.openShopping(TITLE);
    await expectNoSevereA11yViolations(jastiper.page);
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
    await expect(jastiper.page.getByText('Menunggu pihak lain.')).toBeVisible();

    await reloadReady(buyer.page);
    await buyer.page.getByRole('button', { name: 'Setujui tagihan' }).click();
    await expect(buyer.page.getByText('Bayar Rp86.000')).toBeVisible();
    await dimas.pay('Rp86.000');
    await laras.confirmPaymentFromMoney(number);
    await openFromMenu(jastiper.page, 'Pesanan');
    await expect(jastiper.page.getByRole('link', { name: number, exact: true })).toBeVisible();
    await expectNoSevereA11yViolations(jastiper.page);
    await laras.openOrder(number);
    await jastiper.page.getByLabel('Kurir').fill('JNE');
    await jastiper.page.getByLabel('Nomor resi').fill('JNE0123456789');
    await jastiper.page.getByRole('button', { name: 'Catat kirim' }).click();
    await expect(jastiper.page.getByText('Menunggu pihak lain.')).toBeVisible();

    await reloadReady(buyer.page);
    await buyer.page.getByRole('button', { name: 'Barang diterima' }).click();
    await expect(buyer.page.getByRole('radio', { name: '5 bintang' })).toBeVisible();
    await expectNoSevereA11yViolations(buyer.page);
    await dimas.review(5, 'Rapi dan cepat.');
    await expect(buyer.page.getByRole('img', { name: '5 dari 5 bintang' })).toBeVisible();
    await expect(buyer.page.getByText('Rapi dan cepat.')).toBeVisible();
    await expect(buyer.page.getByRole('list', { name: 'Linimasa pesanan' })).toBeVisible();
    await expectNoSevereA11yViolations(buyer.page);

    await reloadReady(jastiper.page);
    await jastiper.page.getByLabel('Balasan').fill('Terima kasih.');
    await jastiper.page.getByRole('button', { name: 'Kirim balasan' }).click();
    await expect(jastiper.page.getByText('Balasan jastiper: Terima kasih.')).toBeVisible();

    await buyer.page.getByRole('link', { name: 'Lihat halaman sesi' }).click();
    await buyer.page.getByRole('link', { name: 'Profil Jastip Mbak Laras' }).click();
    const reviews = buyer.page.getByRole('region', { name: 'Ulasan' });
    await expect(reviews).toContainText('Rapi dan cepat.');
    await expect(reviews).toContainText('Terima kasih.');
    await expect(reviews).toContainText('Rating tampil setelah 3 ulasan.');
    await expectNoSevereA11yViolations(buyer.page);

    await openFromMenu(jastiper.page, 'Laporan keuangan');
    const income = jastiper.page.getByRole('region', { name: 'Laporan Laba Rugi' });
    await expect(income).toContainText(/Pendapatan jasa titip\s*Rp15\.000/);
  },
);
