import { randomUUID } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { APP_URL } from '../../fixtures/env';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { ProposalScreen, StoreDirectoryScreen } from '../../screens/ajuan';
import { DocumentCheckScreen, DocumentScreen } from '../../screens/dokumen';

const SEMARANG = { latitude: -6.9667, longitude: 110.4167 };
const KM_IN_DEGREES = 1 / 111;
const RUN_TAG_LENGTH = 8;

test(
  'E2E-03 Alur A cari toko, ajukan, tawar, tanda tangani, PDF sama, Cek Dokumen',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-DIR-03, FR-PRP-01 sampai 06, BR-PRP-03, FR-DOC-06 sampai 08',
    },
  },
  async ({ asStore, asConsignor, factory }) => {
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const runTag = randomUUID().slice(0, RUN_TAG_LENGTH);
    const store = await asStore({ ownerName: 'Sri Rahayu', name: `Warung Bu Sri ${runTag}` });
    const farStore = await asStore({ ownerName: 'Pemilik Jauh', name: `Toko Jauh ${runTag}` });
    await factory.listing(consignor.organization.id, SEMARANG);
    const near = {
      latitude: SEMARANG.latitude + 1.2 * KM_IN_DEGREES,
      longitude: SEMARANG.longitude,
    };
    await factory.listing(store.organization.id, {
      ...near,
      storeKind: 'WARUNG',
      categories: ['ROTI_KUE_BASAH'],
    });
    const far = { latitude: SEMARANG.latitude + 0.2, longitude: SEMARANG.longitude };
    await factory.listing(farStore.organization.id, { ...far, storeKind: 'KANTIN' });
    await factory.product(consignor.organization.id, { name: 'Roti Manis', sku: 'ROT-0001' });

    const directory = new StoreDirectoryScreen(consignor.page);
    await directory.open();
    await directory.search(runTag);
    const names = await directory.storeNames().allTextContents();
    expect(names).toContain(store.organization.name);
    expect(names).toContain(farStore.organization.name);
    expect(names.indexOf(store.organization.name)).toBeLessThan(
      names.indexOf(farStore.organization.name),
    );
    await expectNoSevereA11yViolations(consignor.page);
    await directory.proposeTo(store.organization.name);

    const proposal = new ProposalScreen(consignor.page);
    await proposal.includeProduct('Roti Manis', { retail: '2000', deposit: '1800' });
    await proposal.preview();
    await expect(consignor.page.getByText(/paling lambat H-1 pukul 17\.00/).first()).toBeVisible();
    await expect(consignor.page.getByText(/Rp10\.000 per kejadian/).first()).toBeVisible();
    await proposal.signAndSend(consignor.user.password);
    await expect(
      consignor.page.getByRole('heading', { name: `Ajuan dengan ${store.organization.name}` }),
    ).toBeVisible();
    const proposalURL = consignor.page.url();

    await store.page.goto(proposalURL.replace(/^https?:\/\/[^/]+/, ''));
    await expectNoSevereA11yViolations(store.page);
    await new ProposalScreen(store.page).counter('Roti Manis', '1750', store.user.password);
    await expect(
      store.page.getByText('Tawaran Anda sudah ditandatangani dan dikirim.'),
    ).toBeVisible();

    await consignor.page.reload();
    await expect(consignor.page.getByText('Berubah').first()).toBeVisible();
    await proposal.accept();
    await expect(consignor.page.getByText('Perjanjian Kerja Sama berlaku.').first()).toBeVisible();

    await consignor.page.getByRole('link', { name: 'Lihat perjanjian' }).click();
    const sheet = new DocumentScreen(consignor.page);
    const download = await sheet.downloadOfficialPDF();
    const consignorPDF = await readFile(await download.path());
    const documentID = consignor.page.url().split('/').pop() ?? '';
    const storeResponse = await store.context.request.get(
      `${APP_URL}/api/documents/${documentID}/pdf`,
    );
    expect(Buffer.compare(await storeResponse.body(), consignorPDF)).toBe(0);

    const code = (await sheet.verifyCodeLink().textContent())?.trim() ?? '';
    const check = new DocumentCheckScreen(consignor.page);
    await check.open(code);
    await check.compare('perjanjian.pdf', consignorPDF);
    await expect(consignor.page.getByText('perjanjian.pdf cocok dengan PDF resmi.')).toBeVisible();
    await check.compare('ubah.pdf', Buffer.concat([consignorPDF, Buffer.from('x')]));
    await expect(
      consignor.page.getByText('ubah.pdf tidak cocok dengan PDF resmi.', { exact: false }),
    ).toBeVisible();
  },
);
