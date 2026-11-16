import { loadData } from '#lib/server/load.ts';
import type { AppNotification } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  inbox: await loadData<{ items: AppNotification[]; unread: number }>(event, '/notifications'),
});
