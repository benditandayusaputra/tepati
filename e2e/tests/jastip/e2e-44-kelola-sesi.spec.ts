import { reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { confirmIdentity } from '../../screens/ajuan';
import { BuyerScreen, codeOf, JastiperScreen, orderNumberOf } from '../../screens/jastip';
import { openFromMenu } from '../../screens/menu';

const TITLE = 'Jastip Solo ke Jogja';

test(
  'E2E-44 Jastiper menutup, membuka lagi, menduplikat, dan membatalkan sesi lewat menu',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-JST-06, FR-JST-07, FR-JST-09, BR-JST-11, BR-JST-12, BR-JST-32',
    },
  },
  async ({ asJastiper, asBuyer, serverClock }) => {
    test.slow();
    const jastiper = await asJastiper({ ownerName: 'Sari Wulandari', name: 'Jastip Sari' });
    const buyer = await asBuyer();
    const sari = new JastiperScreen(jastiper.page);
    const page = jastiper.page;
    const path = await sari.openSession(
      {
        title: TITLE,
        now: await serverClock.now(),
        scheme: 'DEPOSIT',
        quota: '2',
        items: [{ name: 'Keripik Tempe', estimate: '25000' }],
      },
      jastiper.user.password,
    );
    const ayu = new BuyerScreen(buyer.page);
    await ayu.findSession(codeOf(path));
    await ayu.fillLines([{ name: 'Keripik Tempe', qty: '3' }]);
    await ayu.sign(buyer.user.password);
    await ayu.pay('Rp64.000');
    const number = await orderNumberOf(buyer.page);
    await sari.confirmPaymentFromMoney(number);

    const status = (label: string) => page.getByRole('main').getByText(label, { exact: true });
    await openFromMenu(page, 'Sesi');
    await expect(page.getByRole('link', { name: TITLE, exact: true })).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await page.getByRole('link', { name: TITLE, exact: true }).click();
    await expect(status('Menerima pesanan')).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await page.getByRole('button', { name: 'Tutup pesanan sekarang' }).click();
    await page
      .getByRole('dialog', { name: 'Tutup penerimaan pesanan?' })
      .getByRole('button', { name: 'Tutup pesanan sekarang' })
      .click();
    await expect(status('Ditutup')).toBeVisible();

    await page.getByRole('link', { name: 'Ubah sesi' }).click();
    await expect(page.getByRole('heading', { name: 'Ubah sesi' })).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await page.getByLabel('Kuota pesanan').fill('3');
    await page.getByRole('button', { name: 'Simpan perubahan' }).click();
    await expect(status('Menerima pesanan')).toBeVisible();

    await page.getByRole('button', { name: 'Duplikat sebagai draf' }).click();
    await expect(status('Draf')).toBeVisible();
    await expect(page.getByRole('region', { name: 'Katalog' })).toContainText('Keripik Tempe');

    await openFromMenu(page, 'Sesi');
    await page.getByRole('tab', { name: /^Berjalan/ }).click();
    await page.getByRole('link', { name: TITLE, exact: true }).click();
    await expect(status('Menerima pesanan')).toBeVisible();
    await page.getByRole('button', { name: 'Batalkan sesi' }).click();
    const cancel = page.getByRole('dialog', { name: `Batalkan sesi ${TITLE}?` });
    await cancel.getByLabel('Alasan pembatalan').fill('Jadwal kereta berubah');
    await cancel.getByRole('button', { name: 'Batalkan sesi' }).click();
    const identity = page.getByRole('dialog', { name: 'Konfirmasi identitas' });
    await identity.or(status('Dibatalkan')).first().waitFor();
    if (await identity.isVisible()) await confirmIdentity(page, jastiper.user.password);
    await expect(status('Dibatalkan')).toBeVisible();

    await reloadReady(buyer.page);
    const timeline = buyer.page.getByRole('list', { name: 'Linimasa pesanan' });
    await expect(timeline.getByText('Dibatalkan jastiper', { exact: true })).toBeVisible();
    await expect(
      buyer.page.getByRole('main').getByText(/Pengembalian dana Rp64\.000\s+paling lambat/),
    ).toBeVisible();

    await openFromMenu(page, 'Uang');
    const owed = page.getByRole('region', { name: 'Wajib dikembalikan' });
    await expect(owed).toContainText(number);
    await expect(owed).toContainText('Rp64.000');
    await expectNoSevereA11yViolations(page);
  },
);
