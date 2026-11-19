import AxeBuilder from '@axe-core/playwright';
import { test as base, expect, type BrowserContext, type Page } from '@playwright/test';
import { APP_URL, DUMMY_CAPTCHA_TOKEN } from './env';
import {
  Factory,
  Mailbox,
  newApiContext,
  ServerClock,
  type OrganizationType,
  type TestOrganization,
  type TestUser,
} from './server';

export interface Actor {
  user: TestUser;
  context: BrowserContext;
  page: Page;
}

export interface BusinessActor extends Actor {
  organization: TestOrganization;
}

type BusinessOptions = { ownerName?: string; name?: string; cityCode?: string };

interface Fixtures {
  factory: Factory;
  serverClock: ServerClock;
  mailbox: Mailbox;
  asBuyer: (user?: TestUser) => Promise<Actor>;
  asStore: (options?: BusinessOptions) => Promise<BusinessActor>;
  asConsignor: (options?: BusinessOptions) => Promise<BusinessActor>;
  asJastiper: (options?: BusinessOptions) => Promise<BusinessActor>;
}

function businessActor(type: OrganizationType) {
  return async (
    { asBuyer, factory }: { asBuyer: Fixtures['asBuyer']; factory: Factory },
    use: (create: Fixtures['asStore']) => Promise<void>,
  ) => {
    await use(async (options = {}) => {
      const actor = await asBuyer(
        await factory.user({ fullName: options.ownerName ?? 'Pemilik Uji' }),
      );
      const organization = await factory.organization({
        ownerID: actor.user.id,
        type,
        name: options.name,
        cityCode: options.cityCode,
      });
      return { ...actor, organization };
    });
  };
}

const SEVERE_IMPACTS = new Set(['serious', 'critical']);

export const test = base.extend<Fixtures>({
  factory: async ({}, use) => {
    const api = await newApiContext();
    await use(new Factory(api));
    await api.dispose();
  },
  serverClock: async ({}, use) => {
    const api = await newApiContext();
    await use(new ServerClock(api));
    await api.dispose();
  },
  mailbox: async ({}, use) => {
    const api = await newApiContext();
    await use(new Mailbox(api));
    await api.dispose();
  },
  asBuyer: async ({ browser, factory, serviceWorkers }, use) => {
    const contexts: BrowserContext[] = [];
    await use(async (existing) => {
      const user = existing ?? (await factory.user());
      const context = await browser.newContext({
        baseURL: APP_URL,
        locale: 'id-ID',
        serviceWorkers,
      });
      contexts.push(context);
      await signInThroughApi(context, user);
      return { user, context, page: await context.newPage() };
    });
    await Promise.all(contexts.map((context) => context.close()));
  },
  asStore: businessActor('STORE'),
  asConsignor: businessActor('CONSIGNOR'),
  asJastiper: businessActor('JASTIPER'),
});

export async function signInThroughApi(context: BrowserContext, user: TestUser): Promise<void> {
  const response = await context.request.post('/api/auth/login', {
    headers: { origin: APP_URL },
    data: { email: user.email, password: user.password, captcha_token: DUMMY_CAPTCHA_TOKEN },
  });
  expect(response.status()).toBe(200);
}

export async function expectNoSevereA11yViolations(page: Page): Promise<void> {
  const results = await new AxeBuilder({ page }).options({ iframes: false }).analyze();
  const severe = results.violations.filter((violation) =>
    SEVERE_IMPACTS.has(violation.impact ?? ''),
  );
  expect(
    severe.map(
      (violation) =>
        `${violation.id}: ${violation.nodes.map((node) => node.target.join(' ')).join(', ')}`,
    ),
  ).toEqual([]);
}

export { expect };
