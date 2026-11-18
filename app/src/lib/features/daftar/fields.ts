import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { optionsOf } from '#lib/features/titip/labels.ts';
import { LIST_LABELS } from './labels';
import type { ChoiceSpec, FilterField } from './types';

export function searchField(label: string): FilterField {
  return { kind: 'cari', name: 'q', label };
}

export function partnerField(partnerships: PartnershipSummary[]): FilterField {
  return {
    kind: 'pilihan',
    name: 'mitra',
    label: LIST_LABELS.partner,
    placeholder: LIST_LABELS.partnerAll,
    options: partnerships.map((partnership) => ({
      value: partnership.id,
      label: partnership.partner_name,
    })),
  };
}

export function choiceField(spec: ChoiceSpec): FilterField {
  return { kind: 'pilihan', ...spec, options: optionsOf(spec.labels) };
}

export function statusField(labels: Record<string, string>): FilterField {
  return choiceField({
    name: 'status',
    label: LIST_LABELS.status,
    placeholder: LIST_LABELS.statusAll,
    labels,
  });
}

export const DATE_FIELDS: FilterField[] = [
  { kind: 'tanggal', name: 'dari', label: LIST_LABELS.from, hint: LIST_LABELS.zoneHint },
  { kind: 'tanggal', name: 'sampai', label: LIST_LABELS.to },
];
