import type { IconName } from '#lib/ui/ikon.ts';

export const TASK_GROUPS = [
  'Perlu persetujuan Anda',
  'Uang',
  'Antar dan jadwal',
  'Menunggu pihak lain',
] as const;

export const TASK_GROUP_ICONS: Record<string, IconName> = {
  'Perlu persetujuan Anda': 'catat',
  Uang: 'dompet',
  'Antar dan jadwal': 'antar',
  'Menunggu pihak lain': 'jam',
};
