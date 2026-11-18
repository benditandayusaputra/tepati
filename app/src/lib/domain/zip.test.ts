import { describe, expect, it } from 'vitest';
import { unzipStored } from '#lib/testing/unzip.ts';
import { zipStored } from './zip';

const CRC_OFFSET = 14;
const END_SIGNATURE = 0x06054b50;
const END_RECORD_SIZE = 22;
const END_ENTRY_COUNT_OFFSET = 10;
const END_DIRECTORY_OFFSET = 16;
const CENTRAL_HEADER_SIGNATURE = 0x02014b50;
const encoder = new TextEncoder();

function viewOf(bytes: Uint8Array): DataView {
  return new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
}

describe('FR-RPT-12 berkas zip tersimpan', () => {
  it('CRC32 vektor tetap', () => {
    const archive = zipStored([{ name: 'a.txt', data: encoder.encode('123456789') }]);
    expect(viewOf(archive).getUint32(CRC_OFFSET, true)).toBe(0xcbf43926);
  });

  it('dua berkas terbaca kembali dengan nama dan isi utuh', () => {
    const archive = zipStored([
      { name: 'xl/workbook.xml', data: encoder.encode('<workbook/>') },
      { name: 'catatan/Pembukuan Bu Sri.txt', data: encoder.encode('Rp150.000 lunas') },
    ]);
    expect(unzipStored(archive)).toEqual(
      new Map([
        ['xl/workbook.xml', '<workbook/>'],
        ['catatan/Pembukuan Bu Sri.txt', 'Rp150.000 lunas'],
      ]),
    );
  });

  it('nama berkas UTF-8 tetap utuh', () => {
    const archive = zipStored([{ name: 'laporan-ñandú.txt', data: encoder.encode('ok') }]);
    expect([...unzipStored(archive).keys()]).toEqual(['laporan-ñandú.txt']);
  });

  it('tanda tangan PK dan direktori pusat', () => {
    const archive = zipStored([
      { name: 'a.txt', data: encoder.encode('a') },
      { name: 'b.txt', data: encoder.encode('b') },
    ]);
    const end = viewOf(archive.subarray(archive.length - END_RECORD_SIZE));
    expect(end.getUint32(0, true)).toBe(END_SIGNATURE);
    expect(end.getUint16(END_ENTRY_COUNT_OFFSET, true)).toBe(2);
    const directory = end.getUint32(END_DIRECTORY_OFFSET, true);
    expect(viewOf(archive).getUint32(directory, true)).toBe(CENTRAL_HEADER_SIGNATURE);
  });

  it('isi sama menghasilkan berkas yang sama', () => {
    const entries = [{ name: 'a.txt', data: encoder.encode('sama') }];
    expect(zipStored(entries)).toEqual(zipStored(entries));
  });
});
