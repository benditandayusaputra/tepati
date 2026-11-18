import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { gotoReady } from '../../screens/hydration';
import { ReportScreen } from '../../screens/laporan';
import { openFromMenu } from '../../screens/menu';

test(
  'E2E-29 laporan jastip per sesi dan pengeluaran pemesan terbuka dari menu dan bersih axe',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-RPT-07, FR-RPT-09, FR-RPT-11, FR-RPT-14, BR-RPT-01',
    },
  },
  async ({ asJastiper, asBuyer }) => {
    const jastiper = await asJastiper({ ownerName: 'Laras Wulandari', name: 'Jastip Laras' });
    const screen = new ReportScreen(jastiper.page);
    await gotoReady(jastiper.page, '/app');
    await openFromMenu(jastiper.page, 'Laporan');
    await expect(jastiper.page.getByRole('heading', { level: 1, name: 'Laporan' })).toBeVisible();
    await expect(jastiper.page.getByRole('tab', { name: 'Jastip per sesi' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    await expect(
      jastiper.page
        .getByText('Belum ada pesanan jastip pada rentang ini.', { exact: true })
        .filter({ visible: true }),
    ).toBeVisible();
    await expectNoSevereA11yViolations(jastiper.page);
    await screen.selectTab('Pembukuan');
    await expect(jastiper.page.getByRole('link', { name: 'Aktifkan pembukuan' })).toBeVisible();
    await expectNoSevereA11yViolations(jastiper.page);

    const buyer = await asBuyer();
    const buyerScreen = new ReportScreen(buyer.page);
    await gotoReady(buyer.page, '/app');
    await openFromMenu(buyer.page, 'Pengeluaran');
    await expect(buyer.page.getByRole('heading', { level: 1, name: 'Pengeluaran' })).toBeVisible();
    await expect(buyer.page.getByRole('tablist')).toHaveCount(0);
    await expect(buyerScreen.region('Laporan pengeluaran')).toBeVisible();
    await expectNoSevereA11yViolations(buyer.page);
    await buyerScreen.chooseRange('7 hari');
    await expect(buyer.page).toHaveURL(/rentang=7-hari/);
    await expect(buyerScreen.region('Laporan pengeluaran')).toBeVisible();
  },
);
