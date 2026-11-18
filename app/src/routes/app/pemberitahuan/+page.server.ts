import {
  inboxApiPath,
  NOTIFICATIONS_DEPENDENCY,
  type InboxPage,
} from '#lib/features/pemberitahuan/inbox.ts';
import { loadData } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  event.depends(NOTIFICATIONS_DEPENDENCY);
  return {
    inbox: await loadData<InboxPage>(event, inboxApiPath(event.url.searchParams)),
    isOlderPage: event.url.searchParams.has('cursor'),
  };
};
