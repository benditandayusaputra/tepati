import { describe, expect, it } from 'vitest';
import golden from '../../../../api/testdata/golden/proxy-signature.json';
import { signProxyRequest } from './proxy-signature';

describe('tanda tangan proxy sama dengan vektor emas Go', () => {
  for (const vector of golden.cases) {
    it(vector.name, () => {
      expect(signProxyRequest(golden.secret, vector)).toBe(vector.signature);
    });
  }
});
