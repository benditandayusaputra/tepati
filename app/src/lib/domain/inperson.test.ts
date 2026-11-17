import { describe, expect, it } from 'vitest';
import golden from '../../../../api/testdata/golden/inperson.json';
import { bytesToHex, dropPayload, hexToBytes, inPersonCode, payloadHash, stepOf } from './inperson';

const payload = dropPayload(
  golden.payload.client_id,
  golden.payload.partnership_id,
  golden.payload.lines,
);

describe('BR-KLG-10 vektor emas Konfirmasi Langsung sama dengan Go', () => {
  it('hash muatan kanonik sama', async () => {
    expect(bytesToHex(await payloadHash(payload))).toBe(golden.hash_hex);
  });

  it.each(golden.cases)('$name', async (vector) => {
    expect(stepOf(new Date(vector.recorded_at))).toBe(vector.step);
    const hash = await payloadHash(payload);
    expect(await inPersonCode(hexToBytes(vector.key_hex), hash, vector.step)).toBe(vector.code);
  });
});

describe('BR-KLG-03 kode terikat isi', () => {
  it('mengubah satu jumlah menghasilkan kode lain', async () => {
    const [first] = golden.cases;
    if (!first) throw new Error('vektor kosong');
    const changed = dropPayload(payload.client_id, payload.partnership_id, [
      { product_id: payload.lines[0]?.product_id ?? '', qty: 21 },
    ]);
    const code = await inPersonCode(
      hexToBytes(first.key_hex),
      await payloadHash(changed),
      first.step,
    );
    expect(code).not.toBe(first.code);
  });
});
