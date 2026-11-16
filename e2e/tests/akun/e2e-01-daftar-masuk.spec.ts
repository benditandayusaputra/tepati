import {
  expect,
  expectNoSevereA11yViolations,
  signInThroughApi,
  test,
} from '../../fixtures/actors';
import { uniqueEmail } from '../../fixtures/server';
import {
  AccountScreen,
  LoginScreen,
  RegisterScreen,
  SecurityScreen,
  VerifyEmailScreen,
} from '../../screens/akun';

test(
  'E2E-01 daftar, verifikasi email, masuk, lalu keluar dari semua perangkat',
  {
    tag: ['@p0', '@chromium', '@webkit-mobile'],
    annotation: {
      type: 'req',
      description: 'FR-AUTH-01, FR-AUTH-02, FR-AUTH-03, FR-AUTH-05, BR-AUTH-06',
    },
  },
  async ({ page, browser, mailbox }) => {
    const email = uniqueEmail();
    const password = 'roti-manis-pagi-2026';

    const register = new RegisterScreen(page);
    await register.open();
    await expectNoSevereA11yViolations(page);
    await register.register({
      fullName: 'Anton Wijaya',
      email,
      password,
      whatsApp: '0812 3456 7890',
    });
    await expect(page.getByRole('heading', { name: 'Halo, Anton Wijaya' })).toBeVisible();
    await expect(
      page.getByRole('heading', { name: 'Verifikasi email Anda dulu untuk melanjutkan.' }),
    ).toBeVisible();
    await expectNoSevereA11yViolations(page);

    await new VerifyEmailScreen(page).verify(
      await mailbox.linkPath(email, 'verify_email', 'verify_url'),
    );
    await expect(page.getByRole('status')).toHaveText(
      'Email Anda sudah terverifikasi. Semua fitur sudah bisa dipakai.',
    );

    await new AccountScreen(page).logout();
    await expect(page).toHaveURL(/\/masuk$/);
    const login = new LoginScreen(page);
    await login.loginWithPassword(email, password);
    await expect(page.getByRole('heading', { name: 'Halo, Anton Wijaya' })).toBeVisible();
    await expect(page.getByText('Verifikasi email Anda dulu untuk melanjutkan.')).toHaveCount(0);

    const otherDevice = await browser.newContext();
    await signInThroughApi(otherDevice, { id: '', fullName: 'Anton Wijaya', email, password });
    const otherPage = await otherDevice.newPage();
    await otherPage.goto('/app');
    await expect(otherPage.getByRole('heading', { name: 'Halo, Anton Wijaya' })).toBeVisible();

    const security = new SecurityScreen(page);
    await security.open();
    await security.logoutEverywhere();
    await expect(page).toHaveURL(/\/masuk$/);
    await otherPage.goto('/app');
    await expect(otherPage).toHaveURL(/\/masuk\?ke=%2Fapp$/);
    await otherDevice.close();
  },
);
