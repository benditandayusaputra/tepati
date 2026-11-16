import { describe, expect, it } from 'vitest';
import golden from '../../../../api/testdata/golden/canonical.json';
import { canonicalize, sha256Hex } from './canonical';

describe('BR-DOC-01 isi kanonik sama dengan pelaksana Go', () => {
  for (const vector of golden.cases) {
    it(vector.name, async () => {
      const encoded = canonicalize(vector.input);
      expect(encoded).toBe(vector.canonical);
      expect(await sha256Hex(encoded)).toBe(vector.sha256);
    });
  }

  it('menolak pecahan, boolean, dan null', () => {
    expect(() => canonicalize(1.5)).toThrow(TypeError);
    expect(() => canonicalize(true)).toThrow(TypeError);
    expect(() => canonicalize(null)).toThrow(TypeError);
  });
});
