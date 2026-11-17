export interface TimeRange {
  start: number;
  end: number;
}

export interface DayHours {
  weekday: number;
  open: TimeRange[];
  receiving: TimeRange[];
}

export interface WeeklyHours {
  current: DayHours[];
  upcoming: { effective_from: string; days: DayHours[] } | null;
}

export type Timeliness = 'ON_TIME' | 'LATE' | 'AFTER_START' | 'NONE';
export type ClosureKind = 'PLANNED' | 'EMERGENCY' | 'FORCE_MAJEURE';

export interface Closure {
  id: string;
  number: string;
  kind: ClosureKind;
  starts_at: string;
  ends_at: string;
  reason: string;
  pickup_until: string | null;
  cancelled_at: string | null;
  announced_at: string;
  statuses: { partnership_id: string; consignor_name: string; timeliness: Timeliness }[];
}

export interface CalendarDay {
  date: string;
  weekday: number;
  open: TimeRange[];
  receiving: TimeRange[];
  closures: string[];
  is_closed_all_day: boolean;
}

export interface StoreCalendar {
  store_name: string;
  timezone: string;
  days: CalendarDay[];
  closures: Record<string, { number: string; kind: ClosureKind; reason: string; ends_at: string }>;
}

export const CLOSURE_KIND_LABELS: Record<ClosureKind, string> = {
  PLANNED: 'Tutup terjadwal',
  EMERGENCY: 'Tutup darurat',
  FORCE_MAJEURE: 'Keadaan kahar',
};

export const TIMELINESS_LABELS: Record<Timeliness, string> = {
  ON_TIME: 'Tepat waktu',
  LATE: 'Terlambat',
  AFTER_START: 'Setelah toko seharusnya buka',
  NONE: 'Tanpa pemberitahuan',
};

export interface Receipt {
  recipient_name: string;
  sent_at: string;
  delivered_at: string | null;
  read_at: string | null;
}
