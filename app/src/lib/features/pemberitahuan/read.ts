import { requestApi } from '#lib/features/akun/client.ts';
import type { AppNotification } from '#lib/features/titip/records.ts';

export function markOpenedRead(item: AppNotification): void {
  if (!item.read_at) void requestApi('POST', `/notifications/${item.id}/read`);
}
