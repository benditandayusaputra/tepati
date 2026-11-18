import { readFile } from 'node:fs/promises';
import { gotoReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { BookScreen } from '../../screens/buku';

const FORMULA_DESCRIPTION = '=HYPERLINK("https://contoh.test","klik")';

test(
  'E2E-40 arus kas metode langsung, riwayat bahan, ekspor Excel aman rumus',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-AKT-22, FR-AKT-18, BR-AKT-36, BR-RPT-05, EC-68, FR-AKT-07',
    },
  },
  async ({ asConsignor }) => {
    test.slow();
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const page = consignor.page;
    const book = new BookScreen(page);
    await book.activate();
    await book.recordCapital('2000000', FORMULA_DESCRIPTION);
    await book.buyMaterial({
      name: 'Tepung terigu',
      unit: 'gram',
      content: '25000',
      price: '312500',
    });

    await gotoReady(page, '/app/buku/laporan');
    await page.getByRole('tab', { name: 'Arus kas' }).click();
    const flow = page.getByRole('region', { name: 'Laporan Arus Kas' });
    await expect(flow).toContainText(/Setoran modal pemilik\s*Rp2\.000\.000/);
    await expect(flow).toContainText(/Pembelian bahan dan kemasan\s*-Rp312\.500/);
    await expect(flow).toContainText(/Kas dan bank akhir periode\s*Rp1\.687\.500/);
    await expectNoSevereA11yViolations(page);

    const statements = page.waitForEvent('download');
    await page.getByRole('button', { name: 'Unduh Excel' }).click();
    const statementsFile = await statements;
    expect(statementsFile.suggestedFilename()).toMatch(/^laporan-keuangan-.*\.xlsx$/);
    const statementsBytes = await readFile(await statementsFile.path());
    expect(statementsBytes.subarray(0, 2).toString()).toBe('PK');

    await gotoReady(page, '/app/buku/jurnal');
    const journal = page.waitForEvent('download');
    await page.getByRole('link', { name: 'Unduh Excel' }).click();
    const journalFile = await journal;
    expect(journalFile.suggestedFilename()).toMatch(/^jurnal-umum-.*\.xlsx$/);
    const journalText = (await readFile(await journalFile.path())).toString('latin1');
    expect(journalText).toContain("'=HYPERLINK");
    expect(journalText).not.toContain('>=HYPERLINK');

    await gotoReady(page, '/app/buku/bahan');
    await page.getByRole('link', { name: /^Tepung terigu/ }).click();
    const purchase = page.getByRole('row', { name: /Pembelian/ });
    await expect(purchase).toContainText(/25\.000 gram.*Rp312\.500/);
    await expectNoSevereA11yViolations(page);
  },
);
