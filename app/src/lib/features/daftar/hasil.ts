import { CURSOR_PARAM, firstPageHref, type Paging } from '#lib/domain/daftar.ts';
import { LIST_LABELS } from './labels';
import type { LinkAction } from './types';

export interface FailureContext {
  isFiltered: boolean;
  clearHref: string;
  paging?: Paging;
  currentHref: string;
}

export function countLabel(count: number, noun: string, isPaged: boolean): string {
  return isPaged ? `${count} ${noun} di halaman ini` : `${count} ${noun}`;
}

export function failureAction(
  failure: { field: string | null },
  context: FailureContext,
): LinkAction {
  if (context.isFiltered) return { label: LIST_LABELS.clear, href: context.clearHref };
  if (failure.field === CURSOR_PARAM && context.paging) {
    return { label: LIST_LABELS.first, href: firstPageHref(context.paging) };
  }
  return { label: LIST_LABELS.retry, href: context.currentHref };
}
