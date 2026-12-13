import type { CountDetail, DropDetail } from '#lib/features/titip/records.ts';
import type { DisputeLine } from './types';

export function applicableReasons(
  reasons: Record<string, string>,
  measures: Record<string, string>,
  linesFor: (reason: string) => DisputeLine[],
): Record<string, string> {
  return Object.fromEntries(
    Object.entries(reasons).filter(
      ([reason]) => !Object.hasOwn(measures, reason) || linesFor(reason).length > 0,
    ),
  );
}

export function countDisputeLines(
  count: Pick<CountDetail, 'lines'>,
  reason: string,
): DisputeLine[] {
  if (reason === 'REMAINING_QTY_WRONG') {
    return count.lines.map((line) => ({
      key: line.product_id,
      label: line.product_name,
      recorded: line.remaining_qty,
    }));
  }
  return count.lines
    .filter((line) => line.returned_qty > 0)
    .map((line) => ({
      key: line.product_id,
      label: line.product_name,
      recorded: reason === 'RETURN_REASON_WRONG' ? 0 : line.returned_qty,
    }));
}

export function dropDisputeLines(drop: DropDetail): DisputeLine[] {
  return drop.items.map((item) => ({
    key: item.product_id,
    label: item.product_name,
    recorded:
      drop.recorder_side === 'CONSIGNOR'
        ? item.qty_declared
        : (item.qty_received ?? item.qty_declared),
  }));
}
