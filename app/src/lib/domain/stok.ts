export type BatchStatus = 'SAFE' | 'NEAR_EXPIRY' | 'EXPIRED';
export type MovementType = 'RECEIVE' | 'SALE' | 'RETURN' | 'DISPOSAL' | 'ADJUSTMENT';

export interface StockMovement {
  type: MovementType;
  qty: number;
  occurred_at: string;
  source_type: string;
  source_id: string;
  source_number: string;
}

export interface MovementLine extends StockMovement {
  balance: number;
}

export interface StockHolding {
  product_id: string;
  product_name: string;
  photo_file_id: string | null;
  unit: string;
  units: number;
  nearest_expiry: string | null;
  status: BatchStatus;
}

export interface ProductStock {
  product_id: string;
  product_name: string;
  photo_file_id: string | null;
  unit: string;
  partners: number;
  units: number;
  nearest_expiry: string | null;
  status: BatchStatus;
}

const LOCALE = 'id-ID';
const STATUS_RANK: Record<BatchStatus, number> = { SAFE: 0, NEAR_EXPIRY: 1, EXPIRED: 2 };

export function movementLines(movements: StockMovement[]): MovementLine[] {
  const merged = new Map<string, StockMovement>();
  for (const movement of movements) {
    const key = `${movement.type}|${movement.source_type}|${movement.source_id}`;
    const existing = merged.get(key);
    merged.set(key, existing ? { ...existing, qty: existing.qty + movement.qty } : movement);
  }
  let balance = 0;
  return [...merged.values()]
    .map((movement) => {
      balance += movement.qty;
      return { ...movement, balance };
    })
    .reverse();
}

export function currentBalance(lines: MovementLine[]): number {
  return lines[0]?.balance ?? 0;
}

export function stockByProduct(holdings: StockHolding[]): ProductStock[] {
  const products = new Map<string, ProductStock>();
  for (const holding of holdings) {
    const current = products.get(holding.product_id);
    products.set(holding.product_id, current ? combined(current, holding) : firstOf(holding));
  }
  return [...products.values()].toSorted((a, b) =>
    a.product_name.localeCompare(b.product_name, LOCALE),
  );
}

function firstOf(holding: StockHolding): ProductStock {
  const { product_id, product_name, photo_file_id, unit, units, nearest_expiry, status } = holding;
  return {
    product_id,
    product_name,
    photo_file_id,
    unit,
    partners: 1,
    units,
    nearest_expiry,
    status,
  };
}

function combined(current: ProductStock, holding: StockHolding): ProductStock {
  return {
    ...current,
    partners: current.partners + 1,
    units: current.units + holding.units,
    nearest_expiry: earliest(current.nearest_expiry, holding.nearest_expiry),
    status:
      STATUS_RANK[holding.status] > STATUS_RANK[current.status] ? holding.status : current.status,
  };
}

function earliest(a: string | null, b: string | null): string | null {
  if (a === null) return b;
  if (b === null) return a;
  return a <= b ? a : b;
}
