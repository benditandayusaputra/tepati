import { HANDOVER_FILTERS, SEARCH_SORTS, TIER_FILTERS } from '#lib/features/jastip/labels.ts';
import type { Category } from '#lib/features/usaha/types.ts';
import { PRICING_MODELS, STORE_KINDS } from '#lib/features/usaha/types.ts';

export interface Option {
  value: string;
  label: string;
}

export const ENABLED = '1';

export const RADIUS_OPTIONS: Option[] = [
  { value: '0', label: 'Semua jarak' },
  { value: '2', label: 'Sampai 2 km' },
  { value: '5', label: 'Sampai 5 km' },
  { value: '10', label: 'Sampai 10 km' },
  { value: '25', label: 'Sampai 25 km' },
];

function optionsOf(labels: Record<string, string>): Option[] {
  return Object.entries(labels).map(([value, label]) => ({ value, label }));
}

export const STORE_KIND_OPTIONS = optionsOf(STORE_KINDS);
export const MODEL_OPTIONS = optionsOf(PRICING_MODELS);
export const HANDOVER_OPTIONS = optionsOf(HANDOVER_FILTERS);
export const TIER_OPTIONS = optionsOf(TIER_FILTERS);
export const SORT_OPTIONS = optionsOf(SEARCH_SORTS);

export function categoryOptions(categories: Category[]): Option[] {
  return categories.map((category) => ({ value: category.code, label: category.name }));
}

export function categoryNamesOf(categories: Category[]): Record<string, string> {
  return Object.fromEntries(categories.map((category) => [category.code, category.name]));
}
