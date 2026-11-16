import { expect, request, type APIRequestContext } from '@playwright/test';
import { randomUUID } from 'node:crypto';
import { API_URL } from './env';

export interface TestUser {
  id: string;
  fullName: string;
  email: string;
  password: string;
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
