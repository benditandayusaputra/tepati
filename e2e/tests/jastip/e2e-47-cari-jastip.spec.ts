import { gotoReady, reloadReady } from '../../screens/hydration';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { codeOf, JastiperScreen } from '../../screens/jastip';

test(
  'E2E-47 Cari jastip dengan saringan yang tersimpan di alamat',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'FR-JST-13, FR-JST-14, FR-JST-15, FR-JST-16' },
  },
  async ({ asJastiper, page, serverClock }) => {
    test.slow();
    const now = await serverClock.now();
    const [meetupJastiper, courierJastiper] = await Promise.all([
      asJastiper({ ownerName: 'Tari Ayuningtyas', name: 'Jastip Tari' }),
      asJastiper({ ownerName: 'Bagus Prakoso', name: 'Jastip Bagus' }),
    ]);
    const meetupPath = await new JastiperScreen(meetupJastiper.page).openSession(
      {
        title: 'Jastip ketemuan Malang',
        now,
        scheme: 'DEPOSIT',
        quota: '5',
        isMeetup: true,
        items: [{ name: 'Apel', estimate: '30000' }],
      },
      meetupJastiper.user.password,
    );
    const courierPath = await new JastiperScreen(courierJastiper.page).openSession(
      {
        title: 'Jastip ekspedisi Bandung',
        now,
        scheme: 'FULL_UPFRONT',
        quota: '5',
        items: [{ name: 'Brownies', estimate: '40000' }],
      },
      courierJastiper.user.password,
    );
    const card = (path: string) =>
      page.getByRole('listitem').filter({ hasText: `Kode ${codeOf(path)}` });

    await gotoReady(page, '/cari/jastip');
    await page.getByLabel('Serah terima').selectOption('MEETUP');
    await page.getByRole('button', { name: 'Terapkan saringan' }).click();
    await expect(page).toHaveURL(/handover=MEETUP/);
    await expect(card(meetupPath)).toBeVisible();
    await expect(card(courierPath)).toHaveCount(0);

    await page.getByRole('checkbox', { name: 'Bisa bayar DP' }).check();
    await page.getByRole('button', { name: 'Terapkan saringan' }).click();
    await expect(page).toHaveURL(/deposit=1/);
    await reloadReady(page);
    await expect(page.getByLabel('Serah terima')).toHaveValue('MEETUP');
    await expect(page.getByRole('checkbox', { name: 'Bisa bayar DP' })).toBeChecked();
    const meetupCard = card(meetupPath);
    await expect(meetupCard).toContainText('Tingkat 1');
    await meetupCard.getByRole('button', { name: 'Jastip ketemuan Malang' }).click();
    const detail = page.getByRole('dialog', { name: 'Jastip ketemuan Malang' });
    await expect(detail).toContainText('Sisa kuota');
    await expect(detail).toContainText('Belanja');
    await expect(detail).toContainText('Tiba');
    await expect(detail.getByRole('link', { name: 'Pesan lewat sesi ini' })).toHaveAttribute(
      'href',
      `/masuk?ke=${encodeURIComponent(`/jastip/${codeOf(meetupPath)}`)}`,
    );
    await expectNoSevereA11yViolations(page);
  },
);
