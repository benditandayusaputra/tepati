import { PLACE_UNKNOWN } from './labels';
import type { ShoppingLine } from './types';

export interface ShoppingItem {
  name: string;
  qty: number;
  bought: number;
  lines: ShoppingLine[];
}

export interface ShoppingPlace {
  place: string;
  items: ShoppingItem[];
}

export interface ShoppingTotals {
  ordered: number;
  bought: number;
  open: number;
}

const NOT_ORDERED = new Set(['CANCELLED', 'DECLINED_BY_BUYER']);
const UNDECIDED = new Set(['PENDING', 'AWAITING_APPROVAL']);
const BOUGHT = 'BOUGHT';

export function shoppingPlaces(lines: ShoppingLine[]): ShoppingPlace[] {
  const places = new Map<string, Map<string, ShoppingItem>>();
  for (const line of lines) {
    const place = line.place.trim() || PLACE_UNKNOWN;
    const items = places.get(place) ?? new Map<string, ShoppingItem>();
    places.set(place, items);
    const item = items.get(line.name) ?? { name: line.name, qty: 0, bought: 0, lines: [] };
    items.set(line.name, item);
    item.lines.push(line);
    if (!NOT_ORDERED.has(line.status)) item.qty += line.qty;
    if (line.status === BOUGHT) item.bought += line.bought_qty;
  }
  return [...places].map(([place, items]) => ({ place, items: [...items.values()] }));
}

export function shoppingTotals(lines: ShoppingLine[]): ShoppingTotals {
  const totals: ShoppingTotals = { ordered: 0, bought: 0, open: 0 };
  for (const line of lines) {
    if (!NOT_ORDERED.has(line.status)) totals.ordered += line.qty;
    if (line.status === BOUGHT) totals.bought += line.bought_qty;
    if (UNDECIDED.has(line.status)) totals.open += 1;
  }
  return totals;
}
