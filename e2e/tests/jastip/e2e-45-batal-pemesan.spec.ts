import { reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { BuyerScreen, codeOf, JastiperScreen, orderNumberOf } from '../../screens/jastip';
import { openFromMenu } from '../../screens/menu';
import { takePhoto } from '../../screens/titipan';

test(
  'E2E-45 Pemesan membatalkan barang dan pesanan lalu menolak pengembalian yang belum masuk',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'FR-JST-39, 17.13, BR-JST-32, FR-JST-32' },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.slow();
    const jastiper = await asJastiper({ ownerName: 'Rina Kartika', name: 'Jastip Rina' });
    const buyer = await asBuyer();
    const rina = new JastiperScreen(jastiper.page);
    const path = await rina.openSession(
      {
        title: 'Jastip Batu ke Surabaya',
        now: await serverClock.now(),
        scheme: 'DEPOSIT',
        quota: '5',
        items: [
          { name: 'Keripik Tempe', estimate: '25000' },
          { name: 'Apel', estimate: '30000' },
        ],
      },
      jastiper.user.password,
    );
    const ayu = new BuyerScreen(buyer.page);
    await ayu.findSession(codeOf(path));
    await ayu.fillLines([
      { name: 'Keripik Tempe', qty: '1' },
      { name: 'Apel', qty: '1' },
    ]);
    await ayu.sign(buyer.user.password);
    await ayu.pay('Rp53.000');
    const number = await orderNumberOf(buyer.page);
    await rina.confirmPaymentFromMoney(number);

    const page = buyer.page;
    await reloadReady(page);
    await page.getByRole('button', { name: 'Batalkan Apel' }).click();
    await page
      .getByRole('dialog', { name: 'Batalkan Apel?' })
      .getByRole('button', { name: 'Batalkan Apel' })
      .click();
    const apel = page.getByRole('article', { name: 'Apel' });
    await expect(apel.getByText('Dibatalkan', { exact: true })).toBeVisible();
    await page.getByRole('button', { name: 'Batalkan pesanan' }).click();
    const dialog = page.getByRole('dialog', { name: `Batalkan pesanan ${number}?` });
    await dialog.getByLabel('Alasan pembatalan').fill('Salah pilih jastiper');
    await expectNoSevereA11yViolations(page);
    await dialog.getByRole('button', { name: 'Batalkan pesanan' }).click();
    const timeline = page.getByRole('list', { name: 'Linimasa pesanan' });
    await expect(timeline.getByText('Dibatalkan pemesan', { exact: true })).toBeVisible();
    await expect(page.getByText(/Pengembalian dana Rp53\.000\s+paling lambat/)).toBeVisible();

    await openFromMenu(jastiper.page, 'Uang');
    await jastiper.page.getByRole('link', { name: `Catat pengembalian ${number}` }).click();
    await takePhoto(jastiper.page, 'Foto bukti transfer');
    await jastiper.page.getByRole('button', { name: 'Catat pengembalian dana' }).click();
    await expect(
      jastiper.page.getByText('Pengembalian Rp53.000, Menunggu konfirmasi'),
    ).toBeVisible();

    await reloadReady(page);
    const proof = page.getByRole('link', { name: /Lihat bukti Pengembalian/ });
    const proofResponse = await page.request.get((await proof.getAttribute('href')) ?? '');
    expect(proofResponse.status()).toBe(200);
    await page.getByRole('button', { name: `Tolak pengembalian ${number}` }).click();
    const reject = page.getByRole('dialog', { name: 'Tolak pengembalian dana?' });
    await reject.getByLabel('Alasan menolak').fill('Uang belum masuk');
    await reject.getByRole('button', { name: 'Tolak pengembalian' }).click();
    const book = page.getByRole('region', { name: 'Buku uang pesanan' });
    await expect(book).toContainText('Ditolak');
    await expect(book).toContainText('Alasan: Uang belum masuk');

    await openFromMenu(page, 'Pesanan saya');
    await expect(page.getByRole('heading', { name: 'Pesanan saya', level: 1 })).toBeVisible();
    await page.getByRole('tab', { name: /^Batal/ }).click();
    await expect(page.getByRole('link', { name: number, exact: true })).toBeVisible();
    await expectNoSevereA11yViolations(page);
  },
);
