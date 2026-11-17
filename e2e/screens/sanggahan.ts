import type { Page } from '@playwright/test';
import { confirmIdentity } from './ajuan';

export interface Rejection {
  reason: string;
  measure: string;
  productName: string;
  proposed: number;
  note: string;
}

export class CountScreen {
  constructor(private readonly page: Page) {}

  async open(countID: string): Promise<void> {
    await this.page.goto(`/app/hitung/${countID}`);
  }

  async startRejection(): Promise<void> {
    await this.page.getByRole('button', { name: 'Tolak hitungan' }).click();
  }

  async reject(rejection: Rejection): Promise<void> {
    await this.page.getByLabel('Alasan').selectOption({ label: rejection.reason });
    await this.page
      .getByLabel(`${rejection.measure} ${rejection.productName}`)
      .fill(String(rejection.proposed));
    await this.page.getByLabel('Catatan').fill(rejection.note);
    await this.page.getByRole('button', { name: 'Kirim penolakan' }).click();
  }

  async rejectWithoutProposal(rejection: { reason: string; note: string }): Promise<void> {
    await this.page.getByLabel('Alasan').selectOption({ label: rejection.reason });
    await this.page.getByLabel('Catatan').fill(rejection.note);
    await this.page.getByRole('button', { name: 'Kirim penolakan' }).click();
  }

  async openDispute(): Promise<void> {
    await this.page.getByRole('link', { name: /^Sanggahan SG-/ }).click();
  }
}

export class DisputeScreen {
  constructor(private readonly page: Page) {}

  async acceptProposal(password: string): Promise<void> {
    await this.page.getByRole('button', { name: 'Terima usulan' }).click();
    await confirmIdentity(this.page, password);
  }
}

export class SettlementScreen {
  constructor(private readonly page: Page) {}

  async openFirst(): Promise<void> {
    await this.page.goto('/app/setoran');
    await this.page.getByRole('link', { name: /ST-/ }).first().click();
  }

  async startRejection(): Promise<void> {
    await this.page.getByRole('button', { name: 'Tolak Setoran' }).click();
  }
}
