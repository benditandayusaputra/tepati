import type { CatalogItem } from './types';

export interface OrderDraftLine {
  itemID: string;
  name: string;
  estimate: number;
  qty: number;
  cap: number | null;
}

export interface Quote {
  goods: number;
  fee: number;
  shipping: number;
  total: number;
  max: number;
  upfront: number;
}

export class OrderForm {
  lines = $state<OrderDraftLine[]>([]);
  scheme = $state('');
  address = $state('');
  quote = $state<Quote | null>(null);

  constructor(seed: () => { items: CatalogItem[]; scheme: string }) {
    const initial = seed();
    this.scheme = initial.scheme;
    this.lines = initial.items.map((item) => ({
      itemID: item.id,
      name: item.name,
      estimate: item.estimate,
      qty: 0,
      cap: null,
    }));
  }

  body(code: string) {
    return {
      code,
      scheme: this.scheme,
      address: this.address,
      lines: this.lines
        .filter((line) => line.qty > 0)
        .map((line) => ({ item_id: line.itemID, qty: line.qty, cap: line.cap ?? 0 })),
    };
  }
}
