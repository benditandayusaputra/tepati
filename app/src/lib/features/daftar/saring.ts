import { matchesText, type FilterValues } from '#lib/domain/daftar.ts';
import type { Task } from '#lib/features/titip/records.ts';
import type {
  Holding,
  PartnershipSummary,
  Product,
  ProposalSummary,
} from '#lib/features/titip/types.ts';

export type ProductState = 'aktif' | 'cari' | 'arsip';

const DIRECTION_OF: Record<string, boolean> = { masuk: true, keluar: false };

export function productStateOf(product: Product): ProductState {
  if (product.is_archived) return 'arsip';
  return product.is_seeking_stores ? 'cari' : 'aktif';
}

export function filterPartnerships(
  items: PartnershipSummary[],
  filters: FilterValues,
): PartnershipSummary[] {
  return items.filter(
    (item) =>
      matchesText([item.partner_name], filters.q ?? '') &&
      matchesChoice(item.status, filters.status),
  );
}

export function filterProposals(
  items: ProposalSummary[],
  filters: FilterValues,
): ProposalSummary[] {
  const incoming = DIRECTION_OF[filters.arah ?? ''];
  return items.filter(
    (item) =>
      matchesText([item.number, item.other_name], filters.q ?? '') &&
      matchesChoice(item.status, filters.status) &&
      (incoming === undefined || item.is_incoming === incoming),
  );
}

export function filterProducts(items: Product[], filters: FilterValues): Product[] {
  return items.filter(
    (item) =>
      matchesChoice(productStateOf(item), filters.keadaan) &&
      matchesChoice(item.category_code, filters.kategori),
  );
}

export function filterHoldings(items: Holding[], filters: FilterValues): Holding[] {
  return items.filter(
    (item) =>
      matchesText([item.product_name, item.partner_name], filters.q ?? '') &&
      matchesChoice(item.partnership_id, filters.mitra) &&
      matchesChoice(item.status, filters.tanda),
  );
}

export function filterTasks(items: Task[], filters: FilterValues): Task[] {
  return items.filter((item) => matchesChoice(item.group, filters.kelompok));
}

function matchesChoice(value: string, wanted: string | undefined): boolean {
  return !wanted || value === wanted;
}
