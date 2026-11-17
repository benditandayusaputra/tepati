import { countdown } from '#lib/domain/countdown.ts';
import type { DisputeDetail } from './types';

export function deadlineOf(dispute: DisputeDetail, now: number): string | null {
  if (dispute.status === 'ESCALATED' && dispute.escalation_ends_at) {
    return countdown('Catatan asli berlaku', dispute.escalation_ends_at, now).text;
  }
  if (dispute.respond_by === null || dispute.resolved_at !== null) return null;
  const consequence = dispute.is_bounded ? 'Usulan terakhir berlaku' : 'Naik ke Butuh penyelesaian';
  return countdown(consequence, dispute.respond_by, now).text;
}
