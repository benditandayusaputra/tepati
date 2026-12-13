import { describe, expect, it } from 'vitest';
import { COUNT_REJECTION_REASONS } from '#lib/features/titip/labels.ts';
import { COUNT_PROPOSAL_MEASURES } from './labels';
import { applicableReasons, countDisputeLines } from './subjects';

function countWith(returnedQty: number) {
  return {
    lines: [
      {
        product_id: 'roti',
        product_name: 'Roti Manis',
        unit: 'bungkus',
        recorded_qty: 15,
        remaining_qty: 2,
        returned_qty: returnedQty,
        sold_qty: 13 - returnedQty,
        return_reason: returnedQty > 0 ? 'EXPIRED' : '',
        gross_amount: 26000,
        store_amount: 3250,
        consignor_amount: 22750,
      },
    ],
  };
}

function reasonsFor(returnedQty: number): string[] {
  const count = countWith(returnedQty);
  return Object.keys(
    applicableReasons(COUNT_REJECTION_REASONS, COUNT_PROPOSAL_MEASURES, (reason) =>
      countDisputeLines(count, reason),
    ),
  );
}

describe('BR-CNT-10 alasan tolak Hitung Sisa yang bisa diisi koreksinya', () => {
  it('tanpa barang dikembalikan, alasan pengembalian tidak ditawarkan', () => {
    expect(reasonsFor(0)).toEqual(['REMAINING_QTY_WRONG', 'OTHER']);
  });

  it('dengan barang dikembalikan, semua alasan ditawarkan', () => {
    expect(reasonsFor(2)).toEqual(Object.keys(COUNT_REJECTION_REASONS));
  });

  it('alasan tanpa usulan koreksi selalu ditawarkan', () => {
    const reasons = applicableReasons({ OTHER: 'Lainnya' }, COUNT_PROPOSAL_MEASURES, () => []);
    expect(reasons).toEqual({ OTHER: 'Lainnya' });
  });
});
