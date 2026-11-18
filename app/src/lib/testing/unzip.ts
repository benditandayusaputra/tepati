const LOCAL_HEADER_SIGNATURE = 0x04034b50;
const LOCAL_HEADER_SIZE = 30;
const SIZE_OFFSET = 18;
const NAME_LENGTH_OFFSET = 26;
const EXTRA_LENGTH_OFFSET = 28;

export function unzipStored(bytes: Uint8Array): Map<string, string> {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const decoder = new TextDecoder();
  const entries = new Map<string, string>();
  let offset = 0;
  while (view.getUint32(offset, true) === LOCAL_HEADER_SIGNATURE) {
    const size = view.getUint32(offset + SIZE_OFFSET, true);
    const nameLength = view.getUint16(offset + NAME_LENGTH_OFFSET, true);
    const extraLength = view.getUint16(offset + EXTRA_LENGTH_OFFSET, true);
    const nameStart = offset + LOCAL_HEADER_SIZE;
    const dataStart = nameStart + nameLength + extraLength;
    const name = decoder.decode(bytes.subarray(nameStart, nameStart + nameLength));
    entries.set(name, decoder.decode(bytes.subarray(dataStart, dataStart + size)));
    offset = dataStart + size;
  }
  return entries;
}
