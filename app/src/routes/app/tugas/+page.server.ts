import { loadData } from '#lib/server/load.ts';
import type { TaskInbox } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  inbox: await loadData<TaskInbox>(event, '/tasks'),
});
