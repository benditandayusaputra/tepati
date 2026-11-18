import type { RunningOrder } from './types';

export interface TimelineStep {
  label: string;
  isDone: boolean;
}

type StepField = 'agreed_at' | 'bill_issued_at' | 'shipped_at' | 'received_at';

const STEPS: { label: string; field: StepField }[] = [
  { label: 'Disepakati', field: 'agreed_at' },
  { label: 'Tagihan Akhir', field: 'bill_issued_at' },
  { label: 'Dikirim', field: 'shipped_at' },
  { label: 'Diterima', field: 'received_at' },
];

export function timelineOf(order: RunningOrder): TimelineStep[] {
  return STEPS.map((step) => ({ label: step.label, isDone: Boolean(order[step.field]) }));
}
