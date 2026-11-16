import { readFile } from 'node:fs/promises';
import { APP_URL } from '../../fixtures/env';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { DocumentCheckScreen, DocumentScreen } from '../../screens/dokumen';

test(
  'E2E-03 tanda tangani perjanjian, PDF sama di dua akun, Cek Dokumen cocok dan tidak cocok',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'FR-DOC-04 sampai 08, BR-DOC-05, EC-05, FR-SIG-03' },
  },
  async ({ asStore, asConsignor, factory }) => {
    const store = await asStore({ ownerName: 'Sari Wulandari', name: 'Warung Bu Sari' });
    const consignor = await asConsignor({ ownerName: 'Rina Kartika', name: 'Kue Rina' });
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    const documentID = await factory.offeredDocument({
      offererUserID: store.user.id,
      offererOrgID: store.organization.id,
      acceptorOrgID: consignor.organization.id,
      partnershipID,
    });

    const sheet = new DocumentScreen(consignor.page);
    await sheet.open(documentID);
    await expect(
      consignor.page.getByRole('status').filter({ hasText: 'Isi penawaran cocok' }),
    ).toBeVisible();
    await expectNoSevereA11yViolations(consignor.page);
    await sheet.signWithPassword(consignor.user.password);
    await expect(consignor.page.getByText('Dokumen ditandatangani dan berlaku.')).toBeVisible();
    await expect(consignor.page.getByRole('img', { name: 'Dokumen berlaku' })).toBeVisible();

    const download = await sheet.downloadOfficialPDF();
    const consignorPDF = await readFile(await download.path());
    const storeResponse = await store.context.request.get(
      `${APP_URL}/api/documents/${documentID}/pdf`,
    );
    expect(storeResponse.status()).toBe(200);
    expect(Buffer.compare(await storeResponse.body(), consignorPDF)).toBe(0);

    const code = (await sheet.verifyCodeLink().textContent())?.trim() ?? '';
    const check = new DocumentCheckScreen(consignor.page);
    await check.open(code);
    await expect(
      consignor.page.getByRole('img', { name: 'Dokumen terdaftar dan berlaku' }),
    ).toBeVisible();
    await expect(consignor.page.getByText('Warung Bu Sari dan Kue Rina')).toBeVisible();
    await expectNoSevereA11yViolations(consignor.page);

    await check.compare('perjanjian.pdf', consignorPDF);
    await expect(consignor.page.getByText('perjanjian.pdf cocok dengan PDF resmi.')).toBeVisible();
    const reprinted = Buffer.concat([consignorPDF, Buffer.from('\n% dicetak ulang\n')]);
    await check.compare('cetak-ulang.pdf', reprinted);
    await expect(
      consignor.page.getByText('cetak-ulang.pdf tidak cocok dengan PDF resmi.', { exact: false }),
    ).toBeVisible();
  },
);

test(
  'E2E-03 pihak lain mendapat 404 untuk dokumen yang bukan miliknya',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'FR-DOC-10, 26.7 isolasi' },
  },
  async ({ asStore, asConsignor, asBuyer, factory }) => {
    const store = await asStore();
    const consignor = await asConsignor();
    const partnershipID = await factory.partnership(
      store.organization.id,
      consignor.organization.id,
    );
    const documentID = await factory.offeredDocument({
      offererUserID: store.user.id,
      offererOrgID: store.organization.id,
      acceptorOrgID: consignor.organization.id,
      partnershipID,
    });
    const stranger = await asBuyer();
    const response = await stranger.context.request.get(`${APP_URL}/api/documents/${documentID}`);
    expect(response.status()).toBe(404);
  },
);
