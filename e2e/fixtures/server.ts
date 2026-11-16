import { expect, request, type APIRequestContext } from '@playwright/test';
import { randomUUID } from 'node:crypto';
import { API_URL } from './env';

export interface TestUser {
  id: string;
  fullName: string;
  email: string;
  password: string;
}

export type OrganizationType = 'STORE' | 'CONSIGNOR' | 'JASTIPER';

export interface TestOrganization {
  id: string;
  slug: string;
  name: string;
  timezone: string;
}

export interface OrganizationOptions {
  ownerID: string;
  type: OrganizationType;
  name?: string;
  cityCode?: string;
}

export interface DocumentOptions {
  offererUserID: string;
  offererOrgID: string;
  acceptorOrgID: string;
  partnershipID: string;
}

export interface SentEmail {
  template: string;
  payload: Record<string, string>;
}

export class Factory {
  constructor(private readonly api: APIRequestContext) {}

  async user(options: { isVerified?: boolean; fullName?: string } = {}): Promise<TestUser> {
    const response = await this.api.post('/__test/factory/user', {
      data: {
        full_name: options.fullName ?? 'Anton Wijaya',
        email: uniqueEmail(),
        is_verified: options.isVerified ?? true,
      },
    });
    expect(response.ok()).toBe(true);
    const body = (await response.json()) as {
      id: string;
      full_name: string;
      email: string;
      password: string;
    };
    return { id: body.id, fullName: body.full_name, email: body.email, password: body.password };
  }

  async organization(options: OrganizationOptions): Promise<TestOrganization> {
    return this.create<TestOrganization>('/__test/factory/organization', {
      owner_user_id: options.ownerID,
      type: options.type,
      name: options.name,
      city_code: options.cityCode,
    });
  }

  async partnership(storeOrgID: string, consignorOrgID: string): Promise<string> {
    const created = await this.create<{ id: string }>('/__test/factory/partnership', {
      store_org_id: storeOrgID,
      consignor_org_id: consignorOrgID,
    });
    return created.id;
  }

  async offeredDocument(options: DocumentOptions): Promise<string> {
    const created = await this.create<{ id: string }>('/__test/factory/document', {
      offerer_user_id: options.offererUserID,
      offerer_org_id: options.offererOrgID,
      acceptor_org_id: options.acceptorOrgID,
      partnership_id: options.partnershipID,
    });
    return created.id;
  }

  private async create<T>(path: string, data: Record<string, unknown>): Promise<T> {
    const response = await this.api.post(path, { data });
    expect(response.ok()).toBe(true);
    return (await response.json()) as T;
  }
}

export class ServerClock {
  constructor(private readonly api: APIRequestContext) {}

  async advance(duration: string): Promise<void> {
    const response = await this.api.post('/__test/clock', { data: { advance: duration } });
    expect(response.ok()).toBe(true);
  }
}

export class Mailbox {
  constructor(private readonly api: APIRequestContext) {}

  async messagesTo(email: string): Promise<SentEmail[]> {
    const response = await this.api.get('/__test/mailbox', { params: { to: email } });
    expect(response.ok()).toBe(true);
    return (await response.json()) as SentEmail[];
  }

  async linkPath(email: string, template: string, field: string): Promise<string> {
    let link = '';
    await expect
      .poll(async () => {
        const message = (await this.messagesTo(email)).find((item) => item.template === template);
        link = message?.payload[field] ?? '';
        return link;
      })
      .not.toBe('');
    return new URL(link).pathname;
  }
}

export function uniqueEmail(): string {
  return `uji-${randomUUID()}@contoh.id`;
}

export function newApiContext(): Promise<APIRequestContext> {
  return request.newContext({ baseURL: API_URL });
}
