import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import type { IconName } from '#lib/ui/ikon.ts';
import type { IllustrationID } from '#lib/ui/ilustrasi/index.ts';

export interface ChoiceOption {
  value: string;
  label: string;
}

export type FilterField =
  | { kind: 'cari'; name: 'q'; label: string }
  | { kind: 'pilihan'; name: string; label: string; placeholder: string; options: ChoiceOption[] }
  | { kind: 'tanggal'; name: 'dari' | 'sampai'; label: string; hint?: string };

export interface ChoiceSpec {
  name: string;
  label: string;
  placeholder: string;
  labels: Record<string, string>;
}

export interface LinkAction {
  label: string;
  href: string;
}

export interface EmptyState {
  message: string;
  illustration?: IllustrationID;
  icon?: IconName;
  action: LinkAction;
}

export interface ListView<T> {
  caption: string;
  noun: string;
  thumbnailIcon?: IconName;
  columns: TableColumn[];
  rowOf: (item: T) => TableRow;
}

export type RoleEmpty = Record<Role, EmptyState>;
