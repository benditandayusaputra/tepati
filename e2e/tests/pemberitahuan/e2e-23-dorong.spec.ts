import { randomUUID } from 'node:crypto';
import { expect, expectNoSevereA11yViolations, test } from '../../fixtures/actors';
import { deliverPush, stubPushSubscription } from '../../screens/dorong';

interface Inbox {
  data: { items: { id: string; type: string; title: string; link: string }[] };
}

test.use({ serviceWorkers: 'allow' });

test(
  'E2E-23 pemberitahuan dorong aktif, uji kirim sampai, kabar tutup tercatat terkirim',
  {
    tag: ['@p0', '@chromium'],
    annotation: { type: 'req', description: 'FR-NTF-08, FR-NTF-09, BR-NTF-09' },
  },
  async ({ asStore, asConsignor, factory }) => {
    const store = await asStore({ ownerName: 'Sri Rahayu', name: 'Warung Bu Sri' });
    const consignor = await asConsignor({ ownerName: 'Anton Wijaya', name: 'Roti Mas Anton' });
    await factory.openAllDay(store.organization.id);
    await factory.partnership(store.organization.id, consignor.organization.id);
    const sinkID = randomUUID();
    await stubPushSubscription(consignor.context, factory.pushSinkURL(sinkID));

    await consignor.page.goto('/app/pengaturan/pemberitahuan');
    await expectNoSevereA11yViolations(consignor.page);
    await consignor.page.getByRole('button', { name: 'Aktifkan pemberitahuan dorong' }).click();
    await expect(
      consignor.page.getByText('Pemberitahuan dorong aktif di perangkat ini.'),
    ).toBeVisible();
    await consignor.page.getByRole('button', { name: 'Uji kirim' }).click();
    await expect.poll(() => factory.pushesReceived(sinkID)).toBe(1);

    await store.page.goto('/app/jadwal/tutup');
    await store.page.getByLabel('Jenis tutup').selectOption('PLANNED');
    await store.page.getByLabel('Mulai tutup').fill('2030-01-07T00:00');
    await store.page.getByLabel('Buka kembali').fill('2030-01-08T00:00');
    await store.page.getByRole('button', { name: 'Umumkan' }).click();
    await expect(store.page.getByRole('status')).toHaveText(/Pengumuman PT-\d{6}-0001 tersimpan/);
    await expect.poll(() => factory.pushesReceived(sinkID)).toBe(2);

    const inbox = (await (await consignor.page.request.get('/api/notifications')).json()) as Inbox;
    const closure = inbox.data.items.find((item) => item.type === 'CLOSURE_ANNOUNCED');
    expect(closure).toBeDefined();
    await deliverPush(consignor.page, {
      id: closure?.id ?? '',
      title: closure?.title ?? '',
      link: closure?.link ?? '',
    });

    await store.page.goto('/app/jadwal');
    await expect(store.page.getByText(/: terkirim \d/)).toBeVisible();
  },
);
