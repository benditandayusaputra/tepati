import { roundHalfUp, type Model } from './consignment';

const BPS = 10000;
const BPS_PER_TENTH_PERCENT = 10;

export type PriceWarningKind = '' | 'LOSS' | 'LOW_MARGIN';

export interface PriceCheck {
  model: Model;
  price: number;
  commissionBps: number;
  unitCost: number;
  targetBps: number;
}

export interface PriceWarning {
  kind: PriceWarningKind;
  lossPerUnit: number;
  marginBps: number;
}

function roundSigned(numerator: number, denominator: number): number {
  return numerator < 0
    ? -roundHalfUp(-numerator, denominator)
    : roundHalfUp(numerator, denominator);
}

export function checkPrice(check: PriceCheck): PriceWarning {
  if (check.unitCost <= 0 || check.price <= 0) return { kind: '', lossPerUnit: 0, marginBps: 0 };
  const share =
    check.model === 'COMMISSION'
      ? check.price - roundHalfUp(check.price * check.commissionBps, BPS)
      : check.price;
  const marginBps = roundSigned((share - check.unitCost) * BPS, check.price);
  if (share < check.unitCost) {
    return { kind: 'LOSS', lossPerUnit: check.unitCost - share, marginBps };
  }
  return { kind: marginBps < check.targetBps ? 'LOW_MARGIN' : '', lossPerUnit: 0, marginBps };
}

export function marginLabel(bps: number): string {
  const tenths = roundSigned(bps, BPS_PER_TENTH_PERCENT);
  const sign = tenths < 0 ? '-' : '';
  const absolute = Math.abs(tenths);
  const whole = Math.floor(absolute / BPS_PER_TENTH_PERCENT);
  return `${sign}${whole},${absolute % BPS_PER_TENTH_PERCENT}%`;
}
