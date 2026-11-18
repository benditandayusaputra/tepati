import { gotoReady, reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { wibLocal, wibMonthStart } from '../../fixtures/dates';
import { BookScreen } from '../../screens/buku';

const RUN_MINUTE = 31;
const HALF_MONTH_DAYS = 15;
const DAY_MS = 24 * 60 * 60 * 1000;
const MONTH_LABEL = new Intl.DateTimeFormat('id-ID', {
  month: 'long',
  year: 'numeric',
  timeZone: 'UTC',
});

function monthLabelOf(at: Date): string {
  return MONTH_LABEL.format(new Date(`${wibLocal(at).slice(0, 7)}-01T00:00:00Z`));
}

test(
  'E2E-41 subakun bank, tutup bulan dengan daftar periksa, buka kembali dengan konfirmasi identitas',
  {
    tag: ['@p0', '@jam'],
    annotation: {
      type: 'req',
      description: 'FR-AKT-03, BR-AKT-01, BR-AKT-02, FR-AKT-17, BR-AKT-37, BR-AKT-38',
    },
  },
  async ({ asConsignor, serverClock }) => {
    test.slow();
    const started = await serverClock.now();
    const nextMonth = wibMonthStart(started, 1, RUN_MINUTE);
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    const page = consignor.page;
    const book = new BookScreen(page);
    await book.activate();

    await book.addSubaccount('1102 Bank dan dompet digital', 'BCA usaha');
    await expect(page.getByText('Subakun 1102.01 ditambahkan.')).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await book.recordCapital('500000', 'Modal ke BCA', '1102.01 BCA usaha');
    await gotoReady(page, '/app/buku/neraca-saldo');
    await expect(page.getByRole('cell', { name: '1102.01 BCA usaha', exact: true })).toBeVisible();
    await gotoReady(page, '/app/buku/akun');
    await page.getByRole('button', { name: 'Ubah BCA usaha' }).click();
    await expect(page.getByText('Nonaktifkan bisa setelah saldo Rp0.')).toBeVisible();

    await serverClock.set(
      new Date(Math.min(nextMonth.getTime(), started.getTime() + HALF_MONTH_DAYS * DAY_MS)),
    );
    await reloadReady(page);
    await serverClock.set(nextMonth);
    await gotoReady(page, '/app/buku/tutup');
    await expect(page.getByText('Bulan sudah berakhir')).toBeVisible();
    await expect(page.getByText('Neraca saldo seimbang')).toBeVisible();
    await expectNoSevereA11yViolations(page);
    await book.closeMonth();
    await expect(page.getByText(`Periode ${monthLabelOf(started)} ditutup.`)).toBeVisible();
    await expect(page.getByRole('cell', { name: 'Tertutup', exact: true })).toBeVisible();

    await book.reopenMonth('Salah catat tanggal pembelian bahan', consignor.user.password);
    await expect(page.getByRole('cell', { name: /^Dibuka kembali/ })).toBeVisible();
  },
);
