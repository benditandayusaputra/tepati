import { expect, test } from '../../fixtures/actors';
import { gotoReady } from '../../screens/hydration';

test(
  'E2E-26 bilah muat tampil di atas selama pindah halaman',
  {
    tag: ['@p1', '@chromium'],
    annotation: { type: 'req', description: '29.6, 29.9' },
  },
  async ({ asStore }) => {
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    await gotoReady(store.page, '/app');
    let release = (): void => {};
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    await store.page.route('**/__data.json*', async (route) => {
      await held;
      await route.continue();
    });
    const bar = store.page.getByRole('progressbar', { name: 'Memuat halaman' });

    await store.page.getByRole('link', { name: 'Mitra', exact: true }).first().click();
    await expect(bar).toBeVisible();

    release();
    await expect(store.page).toHaveURL(/\/app\/mitra/);
    await expect(bar).toBeHidden();
  },
);
