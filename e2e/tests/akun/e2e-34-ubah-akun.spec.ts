import {
  expect,
  expectNoSevereA11yViolations,
  signInThroughApi,
  test,
} from '../../fixtures/actors';
import { uniqueEmail } from '../../fixtures/server';
import { AccountScreen, ChangeEmailScreen, LoginScreen, SecurityScreen } from '../../screens/akun';
import { gotoReady } from '../../screens/hydration';

const NEW_NAME = 'Anton Wijaya Saputra';
const NEW_PASSWORD = 'kopi-susu-sore-2027';

test(
  'E2E-34 ubah profil, alamat kirim, ganti email, dan ganti kata sandi mengeluarkan perangkat lain',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description: 'FR-AUTH-07, FR-AUTH-08, FR-AUTH-09, FR-AUTH-11, BR-AUTH-08',
    },
  },
  async ({ asBuyer, browser, mailbox }) => {
    const { user, page } = await asBuyer();
    const otherDevice = await browser.newContext();
    await signInThroughApi(otherDevice, user);
    const otherPage = await otherDevice.newPage();

    await gotoReady(page, '/app/profil');
    await expect(page).toHaveURL(/\/app\/pengaturan$/);
    const account = new AccountScreen(page);
    await expectNoSevereA11yViolations(page);
    await account.saveProfile({ fullName: NEW_NAME, whatsApp: '0812 3456 7891' });
    await expect(page.getByText('Profil disimpan.')).toBeVisible();
    await expect(page.getByLabel('Nama lengkap')).toHaveValue(NEW_NAME);
    await expect(page.getByLabel('Nomor WhatsApp')).toHaveValue('081234567891');

    await account.addAddress({
      label: 'Rumah',
      recipient: 'Anton Wijaya',
      phone: '0812 3456 7891',
      address: 'Jl. Pandanaran 12',
      provinceName: 'Jawa Tengah',
      cityName: 'Kota Semarang',
    });
    await expect(page.getByText('Alamat disimpan.')).toBeVisible();
    await expect(page.getByText('Jl. Pandanaran 12, Kota Semarang')).toBeVisible();

    const newEmail = uniqueEmail();
    await account.requestEmailChange(newEmail);
    await new SecurityScreen(page).confirmIdentityWithPassword(user.password);
    await expect(page.getByText(`Tautan dikirim ke ${newEmail}.`, { exact: false })).toBeVisible();

    await new ChangeEmailScreen(page).confirm(
      await mailbox.linkPath(newEmail, 'change_email', 'confirm_url'),
    );
    await expect(page.getByRole('status')).toHaveText(`Email akun Anda sekarang ${newEmail}.`);
    const oldMail = await mailbox.messagesTo(user.email);
    expect(oldMail.map((message) => message.template)).toContain('email_changed');

    const security = new SecurityScreen(page);
    await security.open();
    await expectNoSevereA11yViolations(page);
    await security.changePassword(user.password, NEW_PASSWORD);
    await expect(
      page.getByText('Kata sandi diganti. Semua perangkat lain sudah keluar dari akun.'),
    ).toBeVisible();

    await page.goto('/app');
    await expect(page.getByRole('heading', { name: `Halo, ${NEW_NAME}` })).toBeVisible();
    await otherPage.goto('/app');
    await expect(otherPage).toHaveURL(/\/masuk\?ke=%2Fapp$/);
    await new LoginScreen(otherPage).loginWithPassword(newEmail, NEW_PASSWORD);
    await expect(otherPage.getByRole('heading', { name: `Halo, ${NEW_NAME}` })).toBeVisible();
    await otherDevice.close();
  },
);
