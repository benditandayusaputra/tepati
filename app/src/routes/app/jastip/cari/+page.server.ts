import { loadJastipSearch } from '#lib/server/cari-jastip.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = (event) => loadJastipSearch(event);
