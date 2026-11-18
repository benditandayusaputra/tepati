export interface ZipEntry {
  name: string;
  data: Uint8Array;
}

interface ZipRecord {
  name: Uint8Array;
  data: Uint8Array;
  crc: number;
}

const CRC32_POLYNOMIAL = 0xedb88320;
const CRC32_INITIAL = 0xffffffff;
const BYTE_VALUES = 256;
const BITS_PER_BYTE = 8;
const BYTE_MASK = 0xff;

const LOCAL_HEADER_SIGNATURE = 0x04034b50;
const CENTRAL_HEADER_SIGNATURE = 0x02014b50;
const END_SIGNATURE = 0x06054b50;
const ZIP_VERSION = 20;
const UTF8_NAME_FLAG = 0x0800;
const STORED_METHOD = 0;
const FIXED_DOS_TIME = 0;
const FIXED_DOS_DATE = 0x5c21;
const NONE = 0;

const CRC_TABLE = crcTable();

function crcTable(): Uint32Array {
  const table = new Uint32Array(BYTE_VALUES);
  for (let byte = 0; byte < BYTE_VALUES; byte++) {
    let value = byte;
    for (let bit = 0; bit < BITS_PER_BYTE; bit++) {
      value = value & 1 ? CRC32_POLYNOMIAL ^ (value >>> 1) : value >>> 1;
    }
    table[byte] = value >>> 0;
  }
  return table;
}

function crc32(bytes: Uint8Array): number {
  let crc = CRC32_INITIAL;
  for (const byte of bytes) {
    crc = CRC_TABLE[(crc ^ byte) & BYTE_MASK]! ^ (crc >>> BITS_PER_BYTE);
  }
  return (crc ^ CRC32_INITIAL) >>> 0;
}

export function zipStored(entries: ZipEntry[]): Uint8Array<ArrayBuffer> {
  const encoder = new TextEncoder();
  const parts: Uint8Array[] = [];
  const directory: Uint8Array[] = [];
  let offset = 0;
  for (const entry of entries) {
    const record = { name: encoder.encode(entry.name), data: entry.data, crc: crc32(entry.data) };
    const header = localHeader(record);
    parts.push(header, record.data);
    directory.push(centralHeader(record, offset));
    offset += header.length + record.data.length;
  }
  const directoryBytes = concat(directory);
  const end = endRecord(entries.length, directoryBytes.length, offset);
  return concat([...parts, directoryBytes, end]);
}

function sharedFields(record: ZipRecord): Uint8Array[] {
  return [
    u16(ZIP_VERSION),
    u16(UTF8_NAME_FLAG),
    u16(STORED_METHOD),
    u16(FIXED_DOS_TIME),
    u16(FIXED_DOS_DATE),
    u32(record.crc),
    u32(record.data.length),
    u32(record.data.length),
    u16(record.name.length),
  ];
}

function localHeader(record: ZipRecord): Uint8Array {
  return concat([u32(LOCAL_HEADER_SIGNATURE), ...sharedFields(record), u16(NONE), record.name]);
}

function centralHeader(record: ZipRecord, offset: number): Uint8Array {
  return concat([
    u32(CENTRAL_HEADER_SIGNATURE),
    u16(ZIP_VERSION),
    ...sharedFields(record),
    u16(NONE),
    u16(NONE),
    u16(NONE),
    u16(NONE),
    u32(NONE),
    u32(offset),
    record.name,
  ]);
}

function endRecord(count: number, directorySize: number, directoryOffset: number): Uint8Array {
  return concat([
    u32(END_SIGNATURE),
    u16(NONE),
    u16(NONE),
    u16(count),
    u16(count),
    u32(directorySize),
    u32(directoryOffset),
    u16(NONE),
  ]);
}

function u16(value: number): Uint8Array {
  const view = new DataView(new ArrayBuffer(Uint16Array.BYTES_PER_ELEMENT));
  view.setUint16(0, value, true);
  return new Uint8Array(view.buffer);
}

function u32(value: number): Uint8Array {
  const view = new DataView(new ArrayBuffer(Uint32Array.BYTES_PER_ELEMENT));
  view.setUint32(0, value, true);
  return new Uint8Array(view.buffer);
}

function concat(parts: Uint8Array[]): Uint8Array<ArrayBuffer> {
  const bytes = new Uint8Array(parts.reduce((total, part) => total + part.length, 0));
  let position = 0;
  for (const part of parts) {
    bytes.set(part, position);
    position += part.length;
  }
  return bytes;
}
