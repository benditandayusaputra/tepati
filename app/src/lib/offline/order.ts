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
  errorCode?: string;
  photos?: Blob[];
  sentAt: string | null;
  link: string | null;
}

const PHOTO_FIELD = 'photo_file_ids';

export function withUploadedPhotos(
  body: Record<string, unknown>,
  fileIDs: string[],
): Record<string, unknown> {
  const existing = Array.isArray(body[PHOTO_FIELD]) ? (body[PHOTO_FIELD] as string[]) : [];
  return { ...body, [PHOTO_FIELD]: [...existing, ...fileIDs] };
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
