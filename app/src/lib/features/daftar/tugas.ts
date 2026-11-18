import { TASK_GROUPS } from '#lib/features/tugas/groups.ts';
import { choiceField } from './fields';
import type { EmptyState, FilterField } from './types';

export const TASK_FILTERS = ['kelompok'] as const;

export const TASK_FIELDS: FilterField[] = [
  choiceField({
    name: 'kelompok',
    label: 'Kelompok',
    placeholder: 'Semua kelompok',
    labels: Object.fromEntries(TASK_GROUPS.map((group) => [group, group])),
  }),
];

export const TASKS_EMPTY: EmptyState = {
  message: 'Tidak ada tugas. Semua catatan sudah beres.',
  icon: 'jam',
  action: { label: 'Kembali ke beranda', href: '/app' },
};
