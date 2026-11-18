import { filtersOf } from '#lib/domain/daftar.ts';
import { filterTasks } from '#lib/features/daftar/saring.ts';
import { TASK_FILTERS } from '#lib/features/daftar/tugas.ts';
import type { TaskInbox } from '#lib/features/titip/records.ts';
import { loadData } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, TASK_FILTERS);
  const inbox = await loadData<TaskInbox>(event, '/tasks');
  return { filters, inbox, tasks: filterTasks(inbox.tasks, filters) };
};
