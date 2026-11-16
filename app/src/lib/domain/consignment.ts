export type Model = 'FIXED_DEPOSIT' | 'COMMISSION';

export interface UnitTerms {
  model: Model;
  retailPrice: number;
  depositPrice: number;
  commissionBps: number;
}

export interface Money {
  gross: number;
  store: number;
  consignor: number;
}

const BPS_DENOMINATOR = 10_000;

export function roundHalfUp(numerator: number, denominator: number): number {
  return Math.floor((2 * numerator + denominator) / (2 * denominator));
}

export function moneyOf(terms: UnitTerms, qty: number): Money {
  const gross = qty * terms.retailPrice;
  if (terms.model === 'COMMISSION') {
    const store = roundHalfUp(gross * terms.commissionBps, BPS_DENOMINATOR);
    return { gross, store, consignor: gross - store };
  }
  const consignor = qty * terms.depositPrice;
  return { gross, store: gross - consignor, consignor };
}

export function addMoney(a: Money, b: Money): Money {
  return {
    gross: a.gross + b.gross,
    store: a.store + b.store,
    consignor: a.consignor + b.consignor,
  };
}

export const ZERO_MONEY: Money = { gross: 0, store: 0, consignor: 0 };

export function percentLabel(bps: number): string {
  const whole = Math.floor(bps / 100);
  const fraction = bps % 100;
  if (fraction === 0) return `${whole}%`;
  return `${whole},${String(fraction).padStart(2, '0').replace(/0$/, '')}%`;
}
