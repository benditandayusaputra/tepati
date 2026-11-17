import { readFile } from 'node:fs/promises';
import { gotoReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { addVirtualAuthenticator } from '../../fixtures/passkey';
import { SecurityScreen } from '../../screens/akun';
import { BookScreen } from '../../screens/buku';
import { DocumentCheckScreen, DocumentScreen } from '../../screens/dokumen';

test(
  'E2E-15 Laporan Keuangan diterbitkan dengan passkey, PDF cocok di Cek Dokumen, satu byte diubah tidak cocok',
  {
    tag: ['@p0', '@jam'],
    annotation: { type: 'req', description: 'BR-AKT-35, FR-AKT-18' },
  },
  async ({ asConsignor, serverClock }) => {
    test.slow();
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const page = consignor.page;
    await addVirtualAuthenticator(page);
    const security = new SecurityScreen(page);
    await security.open();
    await security.addPasskey('Ponsel Uji');
    await security.confirmIdentityWithPassword(consignor.user.password);
    await expect(page.getByRole('heading', { name: 'Ponsel Uji' })).toBeVisible();

    const book = new BookScreen(page);
    await book.activate();
    await book.recordCapital('100000');
    await expect(page.getByRole('heading', { name: /^Jurnal JU-/ })).toBeVisible();

    await serverClock.advance('11m');
    await gotoReady(page, '/app/buku/laporan');
    await page.getByRole('button', { name: 'Terbitkan Laporan Keuangan' }).click();
    await security.confirmIdentityWithPasskey();
    await expect(
      page.getByRole('heading', { name: /Laporan Keuangan Roti Mas Anton/ }),
    ).toBeVisible();

    const sheet = new DocumentScreen(page);
    const download = await sheet.downloadOfficialPDF();
    const official = await readFile(await download.path());
    const code = (await sheet.verifyCodeLink().textContent())?.trim() ?? '';
    const check = new DocumentCheckScreen(page);
    await check.open(code);
    await expect(page.getByRole('img', { name: 'Dokumen terdaftar dan berlaku' })).toBeVisible();
    await expect(page.getByText('Rp100.000')).toHaveCount(0);
    await expectNoSevereA11yViolations(page);
    await check.compare('laporan.pdf', official);
    await expect(page.getByText('laporan.pdf cocok dengan PDF resmi.')).toBeVisible();
    const altered = Buffer.from(official);
    altered[altered.length - 2] = (altered[altered.length - 2] ?? 0) ^ 1;
    await check.compare('diubah.pdf', altered);
    await expect(
      page.getByText('diubah.pdf tidak cocok dengan PDF resmi.', { exact: false }),
    ).toBeVisible();
  },
);
