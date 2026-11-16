import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { addVirtualAuthenticator, storedCredentialCount } from '../../fixtures/passkey';
import { AccountScreen, LoginScreen, SecurityScreen } from '../../screens/akun';

test(
  'E2E-02 tambah passkey, masuk dengan passkey, konfirmasi identitas dengan passkey, hapus passkey',
  {
    tag: ['@p0', '@chromium'],
    annotation: {
      type: 'req',
      description:
        'FR-AUTH-17, FR-AUTH-18, FR-AUTH-19, FR-AUTH-20, BR-AUTH-12, BR-AUTH-13, BR-AUTH-14',
    },
  },
  async ({ asBuyer, mailbox, serverClock }) => {
    const { user, page } = await asBuyer();
    const authenticator = await addVirtualAuthenticator(page);
    const security = new SecurityScreen(page);

    await security.open();
    await expectNoSevereA11yViolations(page);
    await security.addPasskey('Laptop Uji');
    await security.confirmIdentityWithPassword(user.password);
    await expect(page.getByRole('status')).toHaveText('Passkey ditambahkan.');
    await expect(page.getByRole('heading', { name: 'Laptop Uji' })).toBeVisible();
    expect(await storedCredentialCount(authenticator)).toBe(1);

    await new AccountScreen(page).logout();
    await expect(page).toHaveURL(/\/masuk$/);
    await new LoginScreen(page).loginWithPasskey();
    await expect(page.getByRole('heading', { name: `Halo, ${user.fullName}` })).toBeVisible();

    await serverClock.advance('11m');
    await security.open();
    await security.deletePasskey('Laptop Uji');
    await security.confirmIdentityWithPasskey();
    await expect(page.getByRole('status')).toHaveText('Passkey dihapus.');
    await expect(page.getByText('Belum ada passkey di akun ini.')).toBeVisible();

    const templates = (await mailbox.messagesTo(user.email)).map((message) => message.template);
    expect(templates).toEqual(expect.arrayContaining(['passkey_added', 'passkey_removed']));
  },
);
