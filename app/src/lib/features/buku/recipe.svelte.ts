import type { CostView } from './types';

const EMPTY_ROWS = 2;

export interface RecipeRow {
  materialID: string;
  qty: number | null;
  isPerUnit: boolean;
}

export class RecipeDraft {
  yieldQty = $state<number | null>(null);
  conversion = $state<number | null>(null);
  rows = $state<RecipeRow[]>([]);

  constructor(seed: () => CostView) {
    const cost = seed();
    this.yieldQty = cost.yield || null;
    this.conversion = cost.conversion_cost || null;
    const saved = cost.items.map((item) => ({
      materialID: item.material_id,
      qty: item.qty,
      isPerUnit: item.is_per_unit,
    }));
    const blanks = Array.from({ length: EMPTY_ROWS }, () => ({
      materialID: '',
      qty: null,
      isPerUnit: false,
    }));
    this.rows = [...saved, ...blanks];
  }

  body() {
    const items = this.rows
      .filter((row) => row.materialID !== '' && (row.qty ?? 0) > 0)
      .map((row) => ({ material_id: row.materialID, qty: row.qty, is_per_unit: row.isPerUnit }));
    return { yield: this.yieldQty ?? 0, conversion_cost: this.conversion ?? 0, items };
  }
}
