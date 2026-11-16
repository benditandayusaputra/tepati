import { describe, expect, it } from 'vitest';
import golden from '../../../../api/testdata/golden/return-path.json';
import { safeReturnPath } from './return-path';

describe('BR-AUTH-05 tujuan setelah masuk hanya jalur relatif', () => {
  for (const vector of golden.cases) {
    it(JSON.stringify(vector.raw), () => {
      expect(safeReturnPath(vector.raw)).toBe(vector.safe);
    });
  }
});
