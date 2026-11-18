import type { JastipSession, JastiperSummary } from './types';

export type SessionGroup = 'berjalan' | 'draf' | 'riwayat';

export const SESSION_GROUPS: SessionGroup[] = ['berjalan', 'draf', 'riwayat'];

export const SESSION_GROUP: Record<string, SessionGroup> = {
  DRAFT: 'draf',
  OPEN: 'berjalan',
  CLOSED: 'berjalan',
  SHOPPING: 'berjalan',
  DELIVERING: 'berjalan',
  COMPLETED: 'riwayat',
  CANCELLED: 'riwayat',
};

const SHOPPING_STATUS = 'SHOPPING';

type SessionProgress = JastiperSummary['sessions'][number];

export interface SessionCardModel {
  session: JastipSession;
  progress: SessionProgress | null;
  hasShopping: boolean;
}

export function sessionCards(
  sessions: JastipSession[],
  progress: SessionProgress[],
): Record<SessionGroup, SessionCardModel[]> {
  const byID = new Map(progress.map((item) => [item.id, item]));
  const groups: Record<SessionGroup, SessionCardModel[]> = { berjalan: [], draf: [], riwayat: [] };
  for (const session of sessions) {
    const group = SESSION_GROUP[session.status] ?? 'riwayat';
    groups[group].push({
      session,
      progress: byID.get(session.id) ?? null,
      hasShopping: group === 'berjalan',
    });
  }
  return groups;
}

export function shoppingFirst(models: SessionCardModel[]): SessionCardModel[] {
  return models.toSorted(
    (a, b) =>
      Number(b.session.status === SHOPPING_STATUS) - Number(a.session.status === SHOPPING_STATUS),
  );
}
