import { describe, expect, it } from 'vitest';
import golden from '../../../../api/testdata/golden/proxy-signature.json';
import { signProxyRequest, signedPathOf } from './proxy-signature';

describe('tanda tangan proxy sama dengan vektor emas Go', () => {
  for (const vector of golden.cases) {
    it(vector.name, () => {
      expect(signProxyRequest(golden.secret, vector)).toBe(vector.signature);
    });
  }
});

describe('jalur API yang ditandatangani', () => {
  it('membuang tanda tanya tanpa kueri agar sama dengan jalur yang diterima API', () => {
    expect(signedPathOf('/public/directory/stores?')).toBe('/public/directory/stores');
  });

  it('mempertahankan kueri yang berisi', () => {
    expect(signedPathOf('/public/directory/stores?q=roti')).toBe('/public/directory/stores?q=roti');
  });
});
