import { readFile } from 'node:fs/promises';
import type { Locator, Page } from '@playwright/test';
import { gotoReady } from './hydration';

export interface DownloadedSheet {
  fileName: string;
  parts: Map<string, string>;
}

const LOCAL_HEADER_SIGNATURE = 0x04034b50;
const LOCAL_HEADER_LENGTH = 30;
const COMPRESSED_SIZE_OFFSET = 18;
const NAME_LENGTH_OFFSET = 26;
const EXTRA_LENGTH_OFFSET = 28;

function unzipStored(bytes: Buffer): Map<string, string> {
  const parts = new Map<string, string>();
  let offset = 0;
  while (offset + LOCAL_HEADER_LENGTH <= bytes.length) {
    if (bytes.readUInt32LE(offset) !== LOCAL_HEADER_SIGNATURE) break;
    const size = bytes.readUInt32LE(offset + COMPRESSED_SIZE_OFFSET);
    const nameLength = bytes.readUInt16LE(offset + NAME_LENGTH_OFFSET);
    const extraLength = bytes.readUInt16LE(offset + EXTRA_LENGTH_OFFSET);
    const nameStart = offset + LOCAL_HEADER_LENGTH;
    const dataStart = nameStart + nameLength + extraLength;
    const name = bytes.toString('utf8', nameStart, nameStart + nameLength);
    parts.set(name, bytes.toString('utf8', dataStart, dataStart + size));
    offset = dataStart + size;
  }
  return parts;
}

export class ReportScreen {
  constructor(private readonly page: Page) {}

  async open(query = ''): Promise<void> {
    await gotoReady(this.page, `/app/laporan${query}`);
  }

  region(title: string): Locator {
    return this.page.getByRole('region', { name: title });
  }

  async selectTab(name: string): Promise<void> {
    await this.page.getByRole('tab', { name, exact: true }).click();
  }

  async chooseRange(label: string): Promise<void> {
    await this.page
      .getByRole('navigation', { name: 'Rentang laporan' })
      .getByRole('link', { name: label, exact: true })
      .click();
  }

  async groupBy(label: string): Promise<void> {
    await this.page
      .getByRole('group', { name: 'Kelompokkan per' })
      .getByRole('button', { name: label, exact: true })
      .click();
  }

  async downloadExcel(): Promise<DownloadedSheet> {
    const [download] = await Promise.all([
      this.page.waitForEvent('download'),
      this.page.getByRole('button', { name: 'Unduh Excel' }).click(),
    ]);
    const bytes = await readFile(await download.path());
    return { fileName: download.suggestedFilename(), parts: unzipStored(bytes) };
  }

  async malformedParts(sheet: DownloadedSheet): Promise<string[]> {
    const entries = [...sheet.parts.entries()];
    return this.page.evaluate((parts) => {
      const parser = new DOMParser();
      return parts
        .filter(([, text]) => {
          const document = parser.parseFromString(text, 'application/xml');
          return document.getElementsByTagName('parsererror').length > 0;
        })
        .map(([name]) => name);
    }, entries);
  }
}
