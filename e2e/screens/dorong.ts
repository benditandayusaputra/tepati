import type { BrowserContext, Page } from '@playwright/test';
import { createECDH, randomBytes } from 'node:crypto';

const AUTH_SECRET_BYTES = 16;

export interface PushPayload {
  id: string;
  title: string;
  link: string;
}

export async function stubPushSubscription(
  context: BrowserContext,
  endpoint: string,
): Promise<void> {
  const curve = createECDH('prime256v1');
  const keys = {
    p256dh: curve.generateKeys().toString('base64url'),
    auth: randomBytes(AUTH_SECRET_BYTES).toString('base64url'),
  };
  await context.grantPermissions(['notifications']);
  await context.addInitScript(
    ({ subscribedEndpoint, subscribedKeys }) => {
      PushManager.prototype.subscribe = async () =>
        ({
          endpoint: subscribedEndpoint,
          toJSON: () => ({ endpoint: subscribedEndpoint, keys: subscribedKeys }),
        }) as unknown as PushSubscription;
    },
    { subscribedEndpoint: endpoint, subscribedKeys: keys },
  );
}

export async function deliverPush(page: Page, payload: PushPayload): Promise<void> {
  const session = await page.context().newCDPSession(page);
  const origin = new URL(page.url()).origin;
  const registrationID = new Promise<string>((resolve) => {
    session.on('ServiceWorker.workerRegistrationUpdated', ({ registrations }) => {
      const registration = registrations.find((item) => item.scopeURL.startsWith(origin));
      if (registration) resolve(registration.registrationId);
    });
  });
  await session.send('ServiceWorker.enable');
  await session.send('ServiceWorker.deliverPushMessage', {
    origin,
    registrationId: await registrationID,
    data: JSON.stringify(payload),
  });
}
