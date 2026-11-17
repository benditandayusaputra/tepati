export type OutboxStatus = 'WAITING' | 'SENT' | 'FAILED';

export interface OutboxEntry {
  id: string;
  partnershipID: string;
  label: string;
  path: string;
  body: Record<string, unknown>;
  linkPrefix: string;
  recordedAt: string;
  status: OutboxStatus;
  error: string;
  sentAt: string | null;
  link: string | null;
}

export function pendingByPartnership(entries: OutboxEntry[]): OutboxEntry[] {
  const blocked = new Set<string>();
  const ready: OutboxEntry[] = [];
  const ordered = [...entries].sort((left, right) =>
    left.recordedAt.localeCompare(right.recordedAt),
  );
  for (const entry of ordered) {
    if (entry.status === 'FAILED') blocked.add(entry.partnershipID);
    if (entry.status === 'WAITING' && !blocked.has(entry.partnershipID)) ready.push(entry);
  }
  return ready;
}
