import { CANCEL_BY, ORDER_STATUS } from './labels';
import type { JastipOrder } from './types';

export type StepState = 'selesai' | 'sekarang' | 'nanti';

export interface TimelineStep {
  key: string;
  label: string;
  at: string | null;
  state: StepState;
}

interface StepFact {
  key: string;
  label: string;
  at: string | null;
  isDone: boolean;
}

export const STEP_LABELS = {
  agreed: 'Disepakati',
  upfront: 'Pembayaran awal',
  shopping: 'Belanja',
  bill: 'Tagihan akhir',
  shipped: 'Dikirim',
  received: 'Diterima',
};

const ENDED = new Set(['CANCELLED', 'DEFAULTED', 'EXPIRED']);
const UNDECIDED = new Set(['PENDING', 'AWAITING_APPROVAL']);
const PAID = 'CONFIRMED';

function firstPaidAt(order: JastipOrder): string | null {
  const payment = order.payments.find((item) => item.kind === 'PAYMENT' && item.status === PAID);
  return payment ? (payment.reviewed_at ?? payment.created_at) : null;
}

function factsOf(order: JastipOrder): StepFact[] {
  const paidAt = firstPaidAt(order);
  const isUpfrontFree = order.upfront === 0 && order.status !== 'AGREED';
  const isShopped =
    order.bill_issued_at !== null && order.lines.every((line) => !UNDECIDED.has(line.status));
  return [
    { key: 'agreed', label: STEP_LABELS.agreed, at: order.agreed_at, isDone: true },
    {
      key: 'upfront',
      label: STEP_LABELS.upfront,
      at: paidAt,
      isDone: paidAt !== null || isUpfrontFree,
    },
    { key: 'shopping', label: STEP_LABELS.shopping, at: null, isDone: isShopped },
    {
      key: 'bill',
      label: STEP_LABELS.bill,
      at: order.bill_issued_at,
      isDone: !!order.bill_issued_at,
    },
    { key: 'shipped', label: STEP_LABELS.shipped, at: order.shipped_at, isDone: order.is_shipped },
    {
      key: 'received',
      label: STEP_LABELS.received,
      at: order.received_at,
      isDone: order.is_received,
    },
  ];
}

function finalLabel(order: JastipOrder): string {
  const cancelled = order.status === 'CANCELLED' ? CANCEL_BY[order.cancel_code ?? ''] : undefined;
  return cancelled ?? ORDER_STATUS[order.status] ?? order.status;
}

function finalStep(order: JastipOrder): StepFact {
  const at = order.status === 'EXPIRED' ? order.upfront_due_at : order.ended_at;
  return { key: 'akhir', label: finalLabel(order), at, isDone: true };
}

export function orderSteps(order: JastipOrder): TimelineStep[] {
  const facts = factsOf(order);
  const lastDone = facts.findLastIndex((fact) => fact.isDone);
  if (ENDED.has(order.status)) {
    return [...facts.slice(0, lastDone + 1), finalStep(order)].map((fact) =>
      stepOf(fact, 'selesai'),
    );
  }
  return facts.map((fact, index) => stepOf(fact, stateAt(index, lastDone)));
}

function stateAt(index: number, lastDone: number): StepState {
  if (index <= lastDone) return 'selesai';
  return index === lastDone + 1 ? 'sekarang' : 'nanti';
}

function stepOf(fact: StepFact, state: StepState): TimelineStep {
  return { key: fact.key, label: fact.label, at: fact.at, state };
}
